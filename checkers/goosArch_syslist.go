package checkers

// knownGOOS and knownGOARCH mirror KnownOS and KnownArch from Go's
// internal/syslist/syslist.go.
//
// The lists are append-only: old values are kept for filename matching
// even after a port is removed, so a static copy stays valid. Keeping them
// in-tree instead of generating them from $GOROOT makes the build independent
// of the Go toolchain version (CI runs both stable and oldstable).
//
// Update them when a new GOOS or GOARCH value is added to Go:
// https://github.com/golang/go/blob/master/src/internal/syslist/syslist.go
var (
	knownGOOS = map[string]bool{
		"aix":       true,
		"android":   true,
		"darwin":    true,
		"dragonfly": true,
		"freebsd":   true,
		"hurd":      true,
		"illumos":   true,
		"ios":       true,
		"js":        true,
		"linux":     true,
		"nacl":      true,
		"netbsd":    true,
		"openbsd":   true,
		"plan9":     true,
		"solaris":   true,
		"wasip1":    true,
		"windows":   true,
		"zos":       true,
	}

	knownGOARCH = map[string]bool{
		"386":         true,
		"amd64":       true,
		"amd64p32":    true,
		"arm":         true,
		"armbe":       true,
		"arm64":       true,
		"arm64be":     true,
		"loong64":     true,
		"mips":        true,
		"mipsle":      true,
		"mips64":      true,
		"mips64le":    true,
		"mips64p32":   true,
		"mips64p32le": true,
		"ppc":         true,
		"ppc64":       true,
		"ppc64le":     true,
		"riscv":       true,
		"riscv64":     true,
		"s390":        true,
		"s390x":       true,
		"sparc":       true,
		"sparc64":     true,
		"wasm":        true,
		"wasm32":      true,
	}
)
