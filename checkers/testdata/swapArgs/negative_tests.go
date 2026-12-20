package checker_test

func pair(x, y int) {}
func compare(x, y, depth int) {
	compare(y, x, depth)
}

func symmetric(x, y, depth int) {
	compare(y, x, depth)
	compare(x, y, depth)
	pair(y, x)
}

func other(a, r, g, b, alpha byte) {
	setARGB(a, r, g, b)
	setARGB(alpha, r, b, g)
	setARGB(a, r, b, g+1)
	setARGB(r, g, a, b)
	setARGB(a, r, g, g)
	f := setARGB
	f(a, r, b, g)
}

func variadic(x, y int, rest ...int) {}

func skip(x, y, rest int) {
	variadic(y, x, rest)
}
