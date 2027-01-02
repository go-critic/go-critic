package checker_test

import "runtime"

func goodGOOS() {
	_ = runtime.GOOS == "linux"
	_ = runtime.GOOS == "darwin"
}

func goodGOARCH() {
	_ = runtime.GOARCH == "amd64"
	_ = runtime.GOARCH == "arm64"
}

func nonConstant() {
	someVar := "linux"
	_ = runtime.GOOS == someVar
	_ = runtime.GOARCH == someVar
}

func emptyString() {
	_ = runtime.GOOS == ""
	_ = runtime.GOARCH == ""
}

func unrelatedComparison() {
	x := "hello"
	_ = x == "world"
}
