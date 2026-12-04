package formatter_test

import "testing"

// PHP drops one newline right after ?>, so HTML starting with a newline
// keeps it only behind another.
func TestFormatter_NewlineAfterCloseTag(test *testing.T) {
	for src, expected := range map[string]string{
		"<?php echo 1; ?>\n\nX<?php echo 2;": "<?php\n\necho 1;?>\n\nX<?php echo 2;",
		"<?php if ($a) { ?>\n\nX<?php }":     "<?php\n\nif ($a) {\n    ;?>\n\nX<?php\n}",
		"<?php echo 1; ?>\r\n\r\nX":          "<?php\n\necho 1;?>\n\r\nX",
		"<?php echo 1; ?>\nX":                "<?php\n\necho 1;?>X",
		"<?php echo 1; ?>X":                  "<?php\n\necho 1;?>X",
	} {
		got := formatFile(test, src)
		if got != expected {
			test.Errorf("%q:\nexpected: %q\ngot: %q\n", src, expected, got)
		}
	}
}
