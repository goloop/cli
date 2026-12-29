package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
)

// Version is the CLI version. Override at build time with -ldflags.
var Version string

func buildVersion() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "v1.2.0"
}

// nameRe is the allowed project-name shape: a lowercase letter followed by
// lowercase letters, digits and single dashes.
var nameRe = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// reserved are project names that must not be used.
var reserved = map[string]bool{
	"go": true, "test": true, "goloop": true, "new": true,
	"build": true, "internal": true, "vendor": true,
}

// validateName reports whether name is an acceptable project name.
func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("project name is required")
	}
	if !nameRe.MatchString(name) {
		return fmt.Errorf("invalid name %q: use lowercase letters, digits and single dashes, starting with a letter", name)
	}
	if reserved[name] {
		return fmt.Errorf("%q is a reserved name", name)
	}
	return nil
}

// validateModule reports whether a --module value can stand in a go.mod file
// as it is: slash-separated elements of ASCII letters, digits and "-", ".",
// "_", "~", none of them empty or starting or ending with a dot.
func validateModule(module string) error {
	for _, part := range strings.Split(module, "/") {
		ok := part != "" && !strings.HasPrefix(part, ".") && !strings.HasSuffix(part, ".")
		for _, r := range part {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			case r == '-', r == '.', r == '_', r == '~':
			default:
				ok = false
			}
		}
		if !ok {
			return fmt.Errorf("invalid --module %q: use a path such as example.com/team/service", module)
		}
	}
	return nil
}

// validateDir reports whether a --dir value is safe to scaffold into. The
// project name is already validated, but the destination directory is caller
// input, so reject a ".." segment that would let the target escape the intended
// location.
func validateDir(dir string) error {
	clean := filepath.Clean(dir)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("invalid --dir %q: must not traverse above the working directory", dir)
	}
	for _, part := range strings.Split(filepath.ToSlash(clean), "/") {
		if part == ".." {
			return fmt.Errorf("invalid --dir %q: must not contain a %q segment", dir, "..")
		}
	}
	return nil
}
