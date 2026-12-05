package testinv

import (
	"path"
	"strings"
)

const (
	extSep   = "."
	testElem = "test"
	nameSep  = "_"
	andSep   = " && "
	orOp     = "||"
)

func knownOS() map[string]bool {
	return setOf("aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux",
		"nacl", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos")
}

func knownArch() map[string]bool {
	return setOf("386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64", "mips", "mipsle",
		"mips64", "mips64le", "mips64p32", "mips64p32le", "ppc", "ppc64", "ppc64le", "riscv", "riscv64",
		"s390", "s390x", "sparc", "sparc64", "wasm")
}

func setOf(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set[n] = true
	}

	return set
}

// fileNameTerms returns the GOOS and GOARCH that the go command reads from the file name, as go/build does.
func fileNameTerms(file string) []string {
	name, _, _ := strings.Cut(path.Base(file), extSep)

	i := strings.Index(name, nameSep)
	if i < 0 {
		return nil
	}

	elems := strings.Split(name[i:], nameSep)
	if last := len(elems) - 1; elems[last] == testElem {
		elems = elems[:last]
	}

	n := len(elems)
	goos, goarch := knownOS(), knownArch()

	switch {
	case n >= 2 && goos[elems[n-2]] && goarch[elems[n-1]]:
		return []string{elems[n-2], elems[n-1]}
	case goos[elems[n-1]] || goarch[elems[n-1]]:
		return []string{elems[n-1]}
	default:
		return nil
	}
}

// fileConstraint joins the file name terms and the //go:build expression with &&, the file name terms first.
func fileConstraint(file, expr string) string {
	terms := fileNameTerms(file)
	if expr == "" {
		return strings.Join(terms, andSep)
	}

	if len(terms) == 0 {
		return expr
	}

	if strings.Contains(expr, orOp) {
		expr = "(" + expr + ")"
	}

	return strings.Join(terms, andSep) + andSep + expr
}
