package php8_test

import (
	"bytes"
	"testing"

	"github.com/rectorphp/php-parser-in-go/pkg/ast"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/printer"
)

func TestExitWithPlainArgumentStaysExit(test *testing.T) {
	root, parserErrors := parsePHP85(`<?php exit(1); die(); exit;`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	for _, statement := range root.(*ast.Root).Stmts {
		expression := statement.(*ast.StmtExpression).Expr
		if _, ok := expression.(*ast.ExprExit); !ok {
			test.Errorf("expected an exit, got %T", expression)
		}
	}
}

// PHP 8.4 turned exit() and die() into functions, so they take named and spread arguments.
func TestExitWithFunctionArgumentsIsFunctionCall(test *testing.T) {
	root, parserErrors := parsePHP85(`<?php exit(status: 1); die(...$arguments); exit(1,); die(...);`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	for _, statement := range root.(*ast.Root).Stmts {
		expression := statement.(*ast.StmtExpression).Expr
		call, ok := expression.(*ast.ExprFunctionCall)
		if !ok {
			test.Errorf("expected a function call, got %T", expression)
			continue
		}
		if len(call.Args) != 1 {
			test.Errorf("expected one argument, got %d", len(call.Args))
		}
	}

	call := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ExprFunctionCall)
	namePart := call.Function.(*ast.Name).Parts[0].(*ast.NamePart)
	if string(namePart.Value) != "exit" {
		test.Errorf("expected the exit name, got %s", namePart.Value)
	}
	if argument := call.Args[0].(*ast.Argument); argument.Name == nil {
		test.Error("expected the status argument name")
	}
}

func TestExitArgumentsPrintBackUnchanged(test *testing.T) {
	source := `<?php
exit(status: 1);
DIE( status : 'failure' );
exit(1,);
exit ( 2 );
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

// The (real) cast is removed from PHP 8 itself, but its token still lexes, so tools can read and rename it.
func TestRealCastIsDoubleCast(test *testing.T) {
	source := `<?php $number = (real) $value; $other = ( REAL )$value;`

	root, parserErrors := parsePHP85(source)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	for _, statement := range root.(*ast.Root).Stmts {
		assign := statement.(*ast.StmtExpression).Expr.(*ast.ExprAssign)
		if _, ok := assign.Expr.(*ast.ExprCastDouble); !ok {
			test.Errorf("expected a double cast, got %T", assign.Expr)
		}
	}

	output := bytes.NewBufferString("")
	root.Accept(printer.NewPrinter(output))
	if output.String() != source {
		test.Errorf("printed output differs from source:\n%s", output.String())
	}
}
