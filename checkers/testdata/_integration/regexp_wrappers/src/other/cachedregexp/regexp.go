package cachedregexp

import "regexp"

func Compile(pattern string) (*regexp.Regexp, error) { return regexp.Compile(pattern) }
func MustCompile(pattern string) *regexp.Regexp      { return regexp.MustCompile(pattern) }
