package php8_test

import (
	"bytes"
	"testing"

	"github.com/rectorphp/php-parser-in-go/pkg/ast"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/printer"
)

// PHP 8.0 allows a trailing comma after the conditions of a match arm.
func TestTrailingCommaInMatchArmConditions(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php match ($a) { 1, 2, => 3, default => 4 };`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	match := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ExprMatch)
	arm := match.Arms[0].(*ast.MatchArm)
	if len(arm.Exprs) != 2 {
		test.Errorf("expected 2 arm conditions, got %d", len(arm.Exprs))
	}
	if len(arm.SeparatorTkns) != 2 {
		test.Errorf("expected 2 arm separator tokens including the trailing comma, got %d", len(arm.SeparatorTkns))
	}
}

func TestTrailingCommaInMatchArmConditionsPrintsBack(test *testing.T) {
	source := `<?php match ( $a ) { 1 , 2 ,
	=> 3 , } ;`
	root, parserErrors := parsePhp8(source)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	output := &bytes.Buffer{}
	root.Accept(printer.NewPrinter(output))
	if output.String() != source {
		test.Errorf("\nexpected: %s\ngot: %s", source, output.String())
	}
}

func TestMatchArmWithoutTrailingCommaStillParses(test *testing.T) {
	for _, source := range []string{
		`<?php match ($a) { 1 => 2 };`,
		`<?php match ($a) { 1, 2 => 3, };`,
		`<?php match ($a) { default => 1 };`,
		`<?php match ($a) {};`,
	} {
		if _, parserErrors := parsePhp8(source); len(parserErrors) != 0 {
			test.Errorf("%s should parse, got errors: %v", source, parserErrors)
		}
	}
}
