package php8_test

import (
	"bytes"
	"testing"

	"github.com/rectorphp/php-parser-in-go/pkg/ast"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/printer"
)

// Since PHP 8.0 an interpolated string and a constant, magic ones included, are
// dereferencable: `"$str"[0]`, `__DIR__[0]`, `FOO[0]`, `"foo$x"->bar`.
func TestInterpolatedStringArrayDimFetch(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php $a = "$str"[0];`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	assign := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ExprAssign)
	dimFetch, ok := assign.Expr.(*ast.ExprArrayDimFetch)
	if !ok {
		test.Fatalf("expected *ast.ExprArrayDimFetch, got %T", assign.Expr)
	}
	if _, ok := dimFetch.Var.(*ast.ScalarEncapsed); !ok {
		test.Errorf("expected dim fetch receiver *ast.ScalarEncapsed, got %T", dimFetch.Var)
	}
}

func TestMagicConstantArrayDimFetch(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php $a = __DIR__[0];`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	assign := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ExprAssign)
	dimFetch, ok := assign.Expr.(*ast.ExprArrayDimFetch)
	if !ok {
		test.Fatalf("expected *ast.ExprArrayDimFetch, got %T", assign.Expr)
	}
	if _, ok := dimFetch.Var.(*ast.ScalarMagicConstant); !ok {
		test.Errorf("expected dim fetch receiver *ast.ScalarMagicConstant, got %T", dimFetch.Var)
	}
}

func TestConstantPropertyFetch(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php FOO->bar;`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	expression := root.(*ast.Root).Stmts[0].(*ast.StmtExpression)
	fetch, ok := expression.Expr.(*ast.ExprPropertyFetch)
	if !ok {
		test.Fatalf("expected *ast.ExprPropertyFetch, got %T", expression.Expr)
	}
	if _, ok := fetch.Var.(*ast.ExprConstFetch); !ok {
		test.Errorf("expected property fetch receiver *ast.ExprConstFetch, got %T", fetch.Var)
	}
}

func TestInterpolatedStringMethodCall(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php "foo$x"->bar();`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	expression := root.(*ast.Root).Stmts[0].(*ast.StmtExpression)
	call, ok := expression.Expr.(*ast.ExprMethodCall)
	if !ok {
		test.Fatalf("expected *ast.ExprMethodCall, got %T", expression.Expr)
	}
	if _, ok := call.Var.(*ast.ScalarEncapsed); !ok {
		test.Errorf("expected method call receiver *ast.ScalarEncapsed, got %T", call.Var)
	}
}

func TestInterpolatedStringFunctionCall(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php "is_$x"(1);`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	expression := root.(*ast.Root).Stmts[0].(*ast.StmtExpression)
	call, ok := expression.Expr.(*ast.ExprFunctionCall)
	if !ok {
		test.Fatalf("expected *ast.ExprFunctionCall, got %T", expression.Expr)
	}
	if _, ok := call.Function.(*ast.ScalarEncapsed); !ok {
		test.Errorf("expected called function *ast.ScalarEncapsed, got %T", call.Function)
	}
}

// A magic constant is not a class name, so `__CLASS__::foo()` stays a syntax error
// as in PHP.
func TestMagicConstantStaticCallIsRejected(test *testing.T) {
	_, parserErrors := parsePhp8(`<?php __CLASS__::foo();`)
	if len(parserErrors) == 0 {
		test.Errorf("expected a parser error for a static call on a magic constant")
	}
}

func TestDereferenceableOperationRoundTrips(test *testing.T) {
	for _, source := range []string{
		`<?php $a = "$str"[0];`,
		`<?php $a = "$str"[0][1];`,
		`<?php "$s"[0];`,
		`<?php "is_$x"(1);`,
		`<?php "is_$search->mode"($item);`,
		`<?php $a = "foo"[0];`,
		`<?php $a = __DIR__[0];`,
		`<?php $a = __FILE__[0][1];`,
		`<?php $a = __LINE__[0];`,
		`<?php $a = FOO[0];`,
		`<?php $a = \FOO[0];`,
		`<?php $a = FOO::BAR[0];`,
		`<?php $a = "foo$x"->bar;`,
		`<?php $a = "foo$x"?->bar();`,
		`<?php $a = "foo$x"::BAR;`,
		`<?php $a = "foo$x"::$bar;`,
		`<?php $a = "foo$x"::bar();`,
		`<?php $a = 'foo'->bar;`,
		`<?php $a = FOO->bar;`,
		`<?php $a = FOO::bar();`,
		`<?php $a = "$str";`,
		`<?php $a = __DIR__ . '/foo';`,
	} {
		root, parserErrors := parsePhp8(source)
		if len(parserErrors) != 0 {
			test.Fatalf("%s: unexpected parser errors: %v", source, parserErrors)
		}
		var buffer bytes.Buffer
		root.Accept(printer.NewPrinter(&buffer))
		if buffer.String() != source {
			test.Errorf("round-trip mismatch:\n  want: %s\n  got:  %s", source, buffer.String())
		}
	}
}
