package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// readMarkers loads one case-insensitive literal per nonblank line.
func readMarkers(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var markers []string
	sc := bufio.NewScanner(file)
	for sc.Scan() {
		if m := strings.TrimSpace(sc.Text()); m != "" {
			markers = append(markers, strings.ToLower(m))
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(markers) == 0 {
		return nil, fmt.Errorf("empty rule file %q", path)
	}
	return markers, nil
}

// skipDirs are directories the scan never descends into.
var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true,
}

// Finding is one marker hit. Line is zero for a hit in the name of an entry
// or in the target of a link, and for a file that could not be scanned.
type Finding struct {
	Path   string
	Line   int
	Marker string
}

// scanMarkers walks root and returns every marker hit in the names and the
// contents of the entries under it, plus an entry for any file it cannot scan
// (see scanFile). It is the core of the check command and is deliberately
// pure for testing.
//
// A symbolic link is checked as the link it is, by its name and its target
// text, and is never followed: what it points at is either inside the tree
// and scanned there, or outside it and not part of the project. Pipes,
// sockets and devices have a name and no content.
func scanMarkers(root string, scanAll bool, markers []string, ruleFile string) ([]Finding, error) {
	// A root given as a link to a directory means the directory.
	if info, err := os.Stat(root); err == nil && info.IsDir() {
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			root = resolved
		}
	}
	// The rule file is told by what it is, not by how its path is spelled:
	// the same file can be reached through a link or a relative path.
	var rules os.FileInfo
	if ruleFile != "" {
		rules, _ = os.Stat(ruleFile)
	}
	needles := make([][]byte, len(markers))
	for i, m := range markers {
		needles[i] = []byte(m)
	}
	var findings []Finding
	var lower []byte
	match := func(path, text string) {
		lower = toLower(lower[:0], []byte(text))
		for i, needle := range needles {
			if bytes.Contains(lower, needle) {
				findings = append(findings, Finding{Path: path, Marker: markers[i]})
			}
		}
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}
		if rules != nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil && os.SameFile(info, rules) {
				return nil
			}
		}
		// The name of the root is the caller's choice of where to look,
		// not a part of what is being checked.
		if path != root {
			match(path, d.Name())
		}
		switch mode := d.Type(); {
		case d.IsDir():
			return nil
		case mode&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				findings = append(findings, Finding{Path: path, Marker: "unscannable (" + err.Error() + ")"})
				return nil
			}
			match(path, target)
			return nil
		case !mode.IsRegular():
			return nil
		}
		hits, ferr := scanFile(path, scanAll, markers, needles)
		findings = append(findings, hits...) // keep partial hits even on error
		if ferr != nil {
			// A file we cannot fully scan (for example an overlong line) is
			// reported so the scanner fails closed: a trace must not be able to
			// hide behind content the scanner skipped.
			findings = append(findings, Finding{Path: path, Marker: "unscannable (" + ferr.Error() + ")"})
		}
		return nil
	})
	return findings, err
}

// toLower appends the lower-case form of text to dst. Text in ASCII, which is
// nearly every line of source, is folded byte by byte into the reused buffer.
func toLower(dst, text []byte) []byte {
	for i, c := range text {
		if c >= 0x80 {
			return append(dst[:len(dst)-i], bytes.ToLower(text)...)
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

// scanFile returns the marker hits in a single file. Unless scanAll is set, a
// file that looks binary (a NUL byte near its start) is skipped: a compiled
// artifact or image is not source and only produces noise. With scanAll the
// scan stays fail-closed and inspects every file.
func scanFile(path string, scanAll bool, markers []string, needles [][]byte) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		// Fail closed: a file the scanner cannot open (permissions, a special
		// file) is reported as unscannable by the caller rather than skipped,
		// so a trace cannot hide behind an open error.
		return nil, err
	}
	defer f.Close()

	br := bufio.NewReader(f)
	if !scanAll {
		head, _ := br.Peek(512)
		if bytes.IndexByte(head, 0) >= 0 {
			return nil, nil
		}
	}

	var findings []Finding
	sc := bufio.NewScanner(br)
	// A generous line cap: legitimate source lines are far smaller, and an
	// overlong line surfaces as a scan error (handled by the caller) rather
	// than being silently dropped.
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	var lower []byte
	line := 0
	for sc.Scan() {
		line++
		lower = toLower(lower[:0], sc.Bytes())
		for i, needle := range needles {
			if bytes.Contains(lower, needle) {
				findings = append(findings, Finding{Path: path, Line: line, Marker: markers[i]})
			}
		}
	}
	if err := sc.Err(); err != nil {
		return findings, err
	}
	return findings, nil
}

// cmdCheck scans a directory (default ".") for project-defined markers and reports
// them. It exits non-zero when any are found.
func cmdCheck(args []string) int {
	scanAll := false
	var dirs []string
	ruleFile := os.Getenv("GOLOOP_DENY_FILE")
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--deny-file":
			i++
			if i >= len(args) || strings.HasPrefix(args[i], "-") {
				fmt.Fprintln(os.Stderr, "check: --deny-file requires a path")
				return 2
			}
			ruleFile = args[i]
		case a == "--all":
			scanAll = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "check: unknown flag %q\n", a)
			return 2
		default:
			dirs = append(dirs, a)
		}
	}
	if len(dirs) > 1 {
		fmt.Fprintln(os.Stderr, "check: accepts at most one directory")
		return 2
	}
	root := "."
	if len(dirs) == 1 {
		root = dirs[0]
	}
	if ruleFile == "" {
		fmt.Fprintln(os.Stderr, "check: specify --deny-file or GOLOOP_DENY_FILE")
		return 2
	}
	ruleFile, err := filepath.Abs(ruleFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	markers, err := readMarkers(ruleFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	findings, err := scanMarkers(root, scanAll, markers, ruleFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check: %v\n", err)
		return 1
	}
	if len(findings) == 0 {
		fmt.Printf("check: clean, no matches in %s\n", root)
		return 0
	}
	for _, f := range findings {
		if f.Line == 0 {
			// A hit in the name or the link target, or an unscannable file.
			fmt.Printf("%s: found %q\n", f.Path, f.Marker)
			continue
		}
		fmt.Printf("%s:%d: found %q\n", f.Path, f.Line, f.Marker)
	}
	fmt.Fprintf(os.Stderr, "check: %d match(es) found\n", len(findings))
	return 1
}
