package php8_test

import (
	"bytes"
	"testing"

	"github.com/rectorphp/php-parser-in-go/pkg/ast"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/printer"
)

func TestCloneWithOneArgumentStaysClone(test *testing.T) {
	root, parserErrors := parsePHP85(`<?php clone $a; clone($a); CLONE ( $a->b );`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	for _, statement := range root.(*ast.Root).Stmts {
		expression := statement.(*ast.StmtExpression).Expr
		if _, ok := expression.(*ast.ExprClone); !ok {
			test.Errorf("expected a clone, got %T", expression)
		}
	}
}

// PHP 8.5 turned clone into a function that takes the properties to change ("clone with").
func TestCloneWithFunctionArgumentsIsFunctionCall(test *testing.T) {
	root, parserErrors := parsePHP85(`<?php
clone($this, ['name' => $name]);
clone($a, withProperties: ['b' => 1],);
clone(object: $a);
clone(...$arguments);
clone($a,);
clone(...);
clone();
`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	expectedArguments := []int{2, 2, 1, 1, 1, 1, 0}
	statements := root.(*ast.Root).Stmts
	if len(statements) != len(expectedArguments) {
		test.Fatalf("expected %d statements, got %d", len(expectedArguments), len(statements))
	}

	for index, statement := range statements {
		expression := statement.(*ast.StmtExpression).Expr
		call, ok := expression.(*ast.ExprFunctionCall)
		if !ok {
			test.Errorf("statement %d: expected a function call, got %T", index, expression)
			continue
		}
		namePart := call.Function.(*ast.Name).Parts[0].(*ast.NamePart)
		if string(namePart.Value) != "clone" {
			test.Errorf("statement %d: expected the clone name, got %s", index, namePart.Value)
		}
		if len(call.Args) != expectedArguments[index] {
			test.Errorf("statement %d: expected %d arguments, got %d", index, expectedArguments[index], len(call.Args))
		}
	}

	withProperties := statements[1].(*ast.StmtExpression).Expr.(*ast.ExprFunctionCall).Args[1].(*ast.Argument)
	if withProperties.Name == nil || string(withProperties.Name.(*ast.Identifier).Value) != "withProperties" {
		test.Error("expected the withProperties argument name")
	}

	placeholder := statements[5].(*ast.StmtExpression).Expr.(*ast.ExprFunctionCall).Args[0].(*ast.Argument)
	if placeholder.VariadicTkn == nil || placeholder.Expr != nil {
		test.Error("expected clone(...) to be a first-class callable")
	}
}

func TestCloneWithInMethodBody(test *testing.T) {
	root, parserErrors := parsePHP85(`<?php
final readonly class Point
{
    public function __construct(public int $x = 0) {}

    public function withX(int $x): static
    {
        return clone ($this, [
            'x' => $x,
        ]);
    }
}
`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	class := root.(*ast.Root).Stmts[0].(*ast.StmtClass)
	method := class.Stmts[1].(*ast.StmtClassMethod)
	statement := method.Stmt.(*ast.StmtStmtList).Stmts[0].(*ast.StmtReturn)
	if _, ok := statement.Expr.(*ast.ExprFunctionCall); !ok {
		test.Errorf("expected a function call, got %T", statement.Expr)
	}
}

func TestCloneArgumentsPrintBackUnchanged(test *testing.T) {
	source := `<?php
clone($this, ['name' => $name]);
CLONE ( $a , withProperties : [] , );
clone(...);
clone( $a );
clone $a;
`

	root, parserErrors := parsePHP85(source)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	output := bytes.NewBufferString("")
	root.Accept(printer.NewPrinter(output))
	if output.String() != source {
		test.Errorf("printed output differs from source:\n%s", output.String())
	}
}
