package checker_test

import "fmt"

func _(s string) {
	_ = fmt.Sprintf(`%q`, s)
	_ = fmt.Sprintf(`foo %q bar`, s)

	_ = fmt.Sprintf("%q", s)
	_ = fmt.Sprintf("foo %q bar", s)

	_ = fmt.Sprintf("%s", s)

	_ = fmt.Sprintf("%#q", s)
	_ = fmt.Sprintf("foo %#q bar", s)
}

func _(name string, err error) {
	_ = fmt.Errorf("open %q: %w", name, err)
	_ = fmt.Errorf("open %s: %w", name, err)
	_ = fmt.Errorf("open %#q: %w", name, err)
	_ = fmt.Errorf(`open "%%s": %w`, err)
}
