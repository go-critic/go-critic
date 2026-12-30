package checker_test

import (
	"bytes"
	"io"
)

func _(w1, w2 *bytes.Buffer) {
	/*! w1.WriteString("foo") should be preferred to the w1.Write([]byte("foo")) */
	w1.Write([]byte("foo"))

	/*! w2.WriteString("bar") should be preferred to the io.WriteString(w2, "bar") */
	io.WriteString(w2, "bar")
}

type bufferedWriter struct{ buf, fallback *bytes.Buffer }

func (w *bufferedWriter) WriteString(s string) (int, error) {
	if w := w.buf; w != nil {
		/*! w.WriteString(s) should be preferred to the w.Write([]byte(s)) */
		return w.Write([]byte(s))
	}
	/*! w.fallback.WriteString(s) should be preferred to the w.fallback.Write([]byte(s)) */
	return w.fallback.Write([]byte(s))
}
