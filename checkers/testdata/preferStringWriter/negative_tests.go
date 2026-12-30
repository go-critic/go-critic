package checker_test

import "io"

func _(wr io.Writer) {
	wr.Write([]byte("foo"))
}

type wrapper struct{ io.Writer }

func (w *wrapper) WriteString(s string) (int, error) {
	if sw, ok := w.Writer.(io.StringWriter); ok {
		return sw.WriteString(s)
	}
	return w.Write([]byte(s))
}
