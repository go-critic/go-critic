package checker_test

import "fmt"

func _(s string) {
	/*! use %q instead of "%s" for quoted strings */
	_ = fmt.Sprintf(`"%s"`, s)
	/*! use %q instead of "%s" for quoted strings */
	_ = fmt.Sprintf(`foo "%s" bar`, s)

	/*! use %q instead of "%s" for quoted strings */
	_ = fmt.Sprintf("\"%s\"", s)
	/*! use %q instead of "%s" for quoted strings */
	_ = fmt.Sprintf("foo \"%s\" bar", s)

	/*! use %#q instead of "`%s`" for backquoted strings */
	_ = fmt.Sprintf("`%s`", s)
	/*! use %#q instead of "`%s`" for backquoted strings */
	_ = fmt.Sprintf("foo `%s` bar", s)
}

func _(name string, err error) {
	/*! use %q instead of "%s" for quoted strings */
	_ = fmt.Errorf(`open "%s": %w`, name, err)
	/*! use %q instead of "%s" for quoted strings */
	_ = fmt.Errorf("open \"%s\": %w", name, err)
	/*! use %#q instead of "`%s`" for backquoted strings */
	_ = fmt.Errorf("open `%s`: %w", name, err)
}
