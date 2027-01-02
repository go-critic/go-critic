package checker_test

import "runtime"

func badGOOS() {
	/*! unknown GOOS value "foobar" */
	_ = runtime.GOOS != "foobar"

	/*! unknown GOOS value "foobar" */
	_ = "foobar" == runtime.GOOS
}

func badGOOSConst() {
	const myOS = "bados"
	/*! unknown GOOS value "bados" */
	_ = runtime.GOOS == myOS
}

func badGOARCH() {
	/*! unknown GOARCH value "amd32" */
	_ = runtime.GOARCH == "amd32"

	/*! unknown GOARCH value "amd32" */
	_ = "amd32" != runtime.GOARCH
}

func badGOARCHConst() {
	const myArch = "x86_64"
	/*! unknown GOARCH value "x86_64" */
	_ = runtime.GOARCH == myArch
}
