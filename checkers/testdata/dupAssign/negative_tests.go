package checker_test

func distinctAssignments(x, y int) {
	x, y = 1, 2
	x, y = y, x
	_, _ = pair()
	x, other := pair()
	_ = other
	x += 1
	x = 2
}

func complexTargets(values []int, ptr *int, field struct{ x int }, x int) {
	values[0], values[0] = 1, 2
	*ptr, *ptr = 1, 2
	field.x, field.x = 1, 2
	x, values[x] = 1, 2
	x, field.x = 1, 2
}
