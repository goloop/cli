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
	return "v1.2.2"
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
// "_", "~", none of them empty or starting or ending with a dot. An element
// the go command refuses for every platform's sake is refused here too, before
// anything is written: a device name of Windows such as CON or NUL, with or
// without an extension, and a short file name such as NAME~1.
func validateModule(module string) error {
	for _, part := range strings.Split(module, "/") {
		ok := part != "" && !strings.HasPrefix(part, ".") && !strings.HasSuffix(part, ".") &&
			!windowsDevice(part) && !windowsShortName(part)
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

// windowsDevice reports whether a path element names a device on Windows,
// whatever its extension.
func windowsDevice(part string) bool {
	base, _, _ := strings.Cut(part, ".")
	switch base = strings.ToUpper(base); base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}

// windowsShortName reports whether a path element, less its extension, ends
// with a tilde and digits, the form Windows gives a shortened file name.
func windowsShortName(part string) bool {
	base, _, _ := strings.Cut(part, ".")
	i := strings.LastIndexByte(base, '~')
	if i < 0 || i == len(base)-1 {
		return false
	}
	for _, r := range base[i+1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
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
