package testapp

import (
	wrapper "example.com/regexp-wrapper-test/src/cachedregexp"
	regexp "example.com/regexp-wrapper-test/src/other/cachedregexp"
	standard "regexp"
)

func compile(dynamic string) {
	_, _ = wrapper.Compile(`a^`)
	_ = wrapper.MustCompile(`(?:a|b|c)   [a-z][a-z]*`)
	_ = wrapper.MustCompile(dynamic)
	_ = regexp.MustCompile(`a^`)
	_ = regexp.MustCompile(`(?:a|b|c)   [a-z][a-z]*`)
	_ = standard.MustCompile(`a^`)
	_ = standard.MustCompile(`(?:a|b|c)   [a-z][a-z]*`)
}
