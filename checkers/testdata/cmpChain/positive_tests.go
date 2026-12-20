package checker_test

type point struct{ X, Y, Z, W int }

func equal(a, b point) bool {
	/*! comparing Z with Y looks inconsistent with the other field comparisons */
	return a.X == b.X && a.Y == b.Y && a.Z == b.Y
}

func longChain(a, b point) bool {
	/*! comparing X with Y looks inconsistent with the other field comparisons */
	return (a.X == b.Y && a.Y == b.Y) && a.Z == b.Z && a.W == b.W
}

func nested(a, b struct{ P point }, ok bool) bool {
	return ok || (a.P.X == b.P.X &&
		/*! comparing Y with Z looks inconsistent with the other field comparisons */
		a.P.Y == b.P.Z &&
		a.P.Z == b.P.Z)
}

func separatePairs(a, b, c, d point) bool {
	return a.X == b.X && c.Y == d.Y &&
		/*! comparing Y with Z looks inconsistent with the other field comparisons */
		a.Y == b.Z && c.Z == d.Z &&
		/*! comparing X with Y looks inconsistent with the other field comparisons */
		c.X == d.Y && a.Z == b.Z
}
