package checker_test

func ntokenClient(ztsURL, ntoken, caCertFile, hdr string) {}

func register(ztsURL, ntoken, hdr, caCertFile string) {
	/*! arguments hdr and caCertFile look swapped, expected caCertFile and hdr */
	ntokenClient(ztsURL, ntoken, hdr, caCertFile)
}

func build(imageName string, features []string, buildContextPath, containerUser, remoteUser, containerUserHomeDir, remoteUserHomeDir string) {
}

func configure(imageName string, features []string, buildContextPath, containerUser, remoteUser, containerUserHomeDir, remoteUserHomeDir string) {
	/*! arguments containerUserHomeDir and remoteUser look swapped, expected remoteUser and containerUserHomeDir */
	build(imageName, features, buildContextPath, containerUser, containerUserHomeDir, remoteUser, remoteUserHomeDir)
}

func setARGB(a, r, g, b byte) {}

func color(A, R, G, B byte) {
	/*! arguments B and G look swapped, expected g and b */
	setARGB(A, R, B, G)
}

func shadowed(x, y, depth int) {
	compare(x, y, depth)
	{
		x, y := y, x
		/*! arguments y and x look swapped, expected x and y */
		compare(y, x, depth)
	}
}
