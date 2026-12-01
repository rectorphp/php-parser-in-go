package formatter_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rectorphp/php-parser-in-go/pkg/ast"
	"github.com/rectorphp/php-parser-in-go/pkg/conf"
	"github.com/rectorphp/php-parser-in-go/pkg/parser"
	"github.com/rectorphp/php-parser-in-go/pkg/version"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/formatter"
	"github.com/rectorphp/php-parser-in-go/pkg/visitor/printer"
)

// formatFile parses src, lays it out from scratch and prints it.
func formatFile(test *testing.T, src string) string {
	test.Helper()
	ver, err := version.New("8.4")
	if err != nil {
		test.Fatal(err)
	}
	root, err := parser.Parse([]byte(src), conf.Config{Version: ver})
	if err != nil {
		test.Fatal(err)
	}
	root.Accept(formatter.NewFormatter())
	var buffer bytes.Buffer
	root.(*ast.Root).Accept(printer.NewPrinter(&buffer))
	return buffer.String()
}

// TestFormatter_OpenTagWithoutStatements formats a file of comments alone
// as it formats its output: one open tag, the comments after it.
func TestFormatter_OpenTagWithoutStatements(test *testing.T) {
	for _, src := range []string{"<?php\n#comment\n", "<?php /* c */", "<?php\n// a\n// b\n", "<?php\n"} {
		once := formatFile(test, src)
		twice := formatFile(test, once)
		if twice != once {
			test.Errorf("%q: formatted %q, then %q", src, once, twice)
		}
		if strings.Count(once, "<?php") != 1 {
			test.Errorf("%q: formatted %q", src, once)
		}
		comments := strings.TrimLeft(strings.TrimPrefix(src, "<?php"), " \n")
		if strings.TrimLeft(strings.TrimPrefix(once, "<?php"), " \n") != comments {
			test.Errorf("%q: formatted %q", src, once)
		}
	}
}

// TestFormatter_OpenTagOfRemovedStatements formats a file whose statements
// a visitor removed, with the open tag they held, as a file of its
// comments alone.
func TestFormatter_OpenTagOfRemovedStatements(test *testing.T) {
	ver, err := version.New("8.4")
	if err != nil {
		test.Fatal(err)
	}
	root, err := parser.Parse([]byte("<?php\necho 1;\n#comment\n"), conf.Config{Version: ver})
	if err != nil {
		test.Fatal(err)
	}
	root.(*ast.Root).Stmts = nil
	root.Accept(formatter.NewFormatter())
	var buffer bytes.Buffer
	root.(*ast.Root).Accept(printer.NewPrinter(&buffer))
	if got := buffer.String(); got != formatFile(test, "<?php\n#comment\n") || got != formatFile(test, got) {
		test.Errorf("formatted %q", got)
	}
}
