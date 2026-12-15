package checker_test

func repeatedAssignments(x, y int, values []int) {
	/*! assignment to "x" is repeated */
	x, x = 1, 10

	x,
		/*! assignment to "x" is repeated */
		x,
		x = 1, 2, 3

	/*! assignment to "x" is repeated */
	/*! assignment to "y" is repeated */
	x, y, x, y = 1, 2, 3, 4

	/*! assignment to "x" is repeated */
	x, _, values[0], x = 1, 2, 3, 4

	/*! assignment to "x" is repeated */
	(x), (x) = pair()
}

func pair() (int, int) {
	return 1, 2
}
