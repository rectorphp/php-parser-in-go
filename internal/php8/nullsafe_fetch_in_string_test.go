package php8_test

import (
	"bytes"
	"testing"

	"github.com/rectorphp/php-parser-in-go/pkg/ast"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/printer"
)

// PHP 8.0 reads "$user?->name" as a nullsafe property fetch, like "$user->name".
func TestNullsafePropertyFetchInString(test *testing.T) {
	root, parserErrors := parsePhp8(`<?php "a $user?->name b";`)
	if len(parserErrors) != 0 {
		test.Fatalf("unexpected parser errors: %v", parserErrors)
	}

	encapsed := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ScalarEncapsed)
	if len(encapsed.Parts) != 3 {
		test.Fatalf("expected 3 parts, got %d", len(encapsed.Parts))
	}

	fetch, ok := encapsed.Parts[1].(*ast.ExprNullsafePropertyFetch)
	if !ok {
		test.Fatalf("expected *ast.ExprNullsafePropertyFetch, got %T", encapsed.Parts[1])
	}
	if name := string(fetch.Prop.(*ast.Identifier).Value); name != "name" {
		test.Errorf("expected property name, got %s", name)
	}
}

func TestNullsafePropertyFetchInStringPrintsBack(test *testing.T) {
	for _, source := range []string{
		`<?php "$user?->name?->first $user->name";`,
		"<?php `ls $user?->dir`;",
		"<?php <<<TEXT\na $user?->name\nTEXT;",
		`<?php "$user?-> $user? $user?->1";`,
	} {
		root, parserErrors := parsePhp8(source)
		if len(parserErrors) != 0 {
			test.Errorf("%s should parse, got errors: %v", source, parserErrors)
			continue
		}

		output := &bytes.Buffer{}
		root.Accept(printer.NewPrinter(output))
		if output.String() != source {
			test.Errorf("\nexpected: %s\ngot: %s", source, output.String())
		}
	}
}
