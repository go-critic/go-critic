package checker_test

func consistent(a, b, c point) {
	_ = a.X == b.X && a.Y == b.Y && a.Z == b.Z
	_ = a.X == b.X && a.Y == b.Z
	_ = a.X == b.X && a.Y == b.Y && a.Z == b.Y && a.W == b.Z
	_ = a.X == b.X && a.Y == b.Y && a.Z == c.Y
	_ = a.X == b.X && a.Y == b.Y && a.Z == a.Y
	_ = a.X == b.X && a.Y == b.Y && a.Z != b.Y
	_ = a.X == b.X && a.Y == b.Y || a.Z == b.Y
	_ = a.X == b.X && a.X == b.X && a.Z == b.Y
}

func ranges(a, b struct{ X, Y, Min, Max, ID, ID2 int }) {
	_ = a.X == b.X && a.Y == b.Y && a.Min == b.Max
	_ = a.X == b.X && a.Y == b.Y && a.ID2 == b.ID
}
