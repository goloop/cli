package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func markersOf(findings []Finding) map[string]string {
	out := map[string]string{}
	for _, f := range findings {
		out[filepath.Base(f.Path)] += f.Marker + ";"
	}
	return out
}

// A marker in the name of a file or a directory is a hit, like one in the
// text; the name of the directory being checked is not.
func TestScanMarkersChecksNames(t *testing.T) {
	root := filepath.Join(t.TempDir(), "forbidden-root")
	write(t, filepath.Join(root, "FORBIDDEN.md"), "clean\n")
	write(t, filepath.Join(root, ".forbidden", "notes.txt"), "clean\n")
	write(t, filepath.Join(root, "ok.txt"), "clean\n")
	findings, err := scanMarkers(root, false, []string{"forbidden"}, "")
	if err != nil {
		t.Fatal(err)
	}
	got := markersOf(findings)
	if len(findings) != 2 || got["FORBIDDEN.md"] == "" || got[".forbidden"] == "" {
		t.Fatalf("findings: %+v", findings)
	}
	for _, f := range findings {
		if f.Line != 0 {
			t.Fatalf("a name hit carries line %d", f.Line)
		}
	}
}

// Links are checked by name and target and never followed; a pipe in the tree
// does not stall the scan.
func TestScanMarkersSpecialEntries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symbolic links and named pipes")
	}
	root := t.TempDir()
	outside := t.TempDir()
	write(t, filepath.Join(outside, "secret.txt"), "forbidden\n")
	write(t, filepath.Join(root, "real", "a.txt"), "clean\n")
	for name, target := range map[string]string{
		"dirlink": "real", "broken": "missing", "out": filepath.Join(outside, "secret.txt"), "named": "forbidden-target",
	} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	makePipe(t, filepath.Join(root, "pipe"))
	type result struct {
		findings []Finding
		err      error
	}
	done := make(chan result, 1)
	go func() {
		findings, err := scanMarkers(root, false, []string{"forbidden"}, "")
		done <- result{findings, err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatal(r.err)
		}
		if got := markersOf(r.findings); len(r.findings) != 1 || got["named"] != "forbidden;" {
			t.Fatalf("findings: %+v", r.findings)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the scan stalled on a special file")
	}

	// A link given as the directory to check means the directory behind it.
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	findings, err := scanMarkers(link, false, []string{"forbidden"}, "")
	if err != nil || len(findings) != 1 || findings[0].Line != 1 {
		t.Fatalf("root link: %+v, %v", findings, err)
	}
}

func TestToLower(t *testing.T) {
	buf := []byte("kept:")
	for _, text := range []string{"", "Plain ASCII Line", "ÄÖÜ Straße", "ascii then ПРИВІТ", "\xff\xfeBroken"} {
		got := string(toLower(buf[:5], []byte(text)))
		if want := "kept:" + strings.ToLower(text); got != want {
			t.Errorf("toLower(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestValidateModule(t *testing.T) {
	for _, ok := range []string{"example.com/team/service", "github.com/example/my-svc", "svc", "example.com/a_b/v2", "example.com/~user/x"} {
		if err := validateModule(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "a b", "a\nrequire x v1", "a//b", "/a", "a/", "a/.hidden", "a/b.", `a"b`, "приклад/x", "a/../b"} {
		if err := validateModule(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	dir := t.TempDir()
	if code := cmdNew([]string{"svc", "--dir", dir, "--module", "bad module"}); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "svc")); err == nil {
		t.Fatal("a project was created for an invalid module path")
	}
}

func BenchmarkScanFile(b *testing.B) {
	path := filepath.Join(b.TempDir(), "big.go")
	line := "\tfmt.Fprintf(os.Stderr, \"Check: %d Match(es) Found In The Tree\\n\", len(findings))\n"
	if err := os.WriteFile(path, []byte(strings.Repeat(line, 20000)), 0o644); err != nil {
		b.Fatal(err)
	}
	markers := []string{"alpha-marker", "beta-marker", "gamma-marker", "delta-marker"}
	needles := make([][]byte, len(markers))
	for i, m := range markers {
		needles[i] = []byte(m)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := scanFile(path, false, markers, needles); err != nil {
			b.Fatal(err)
		}
	}
}

// The rule file is passed over however its path is spelled.
func TestRuleFileReachedThroughLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symbolic links")
	}
	base := t.TempDir()
	root, via := filepath.Join(base, "root"), filepath.Join(base, "via")
	write(t, filepath.Join(root, "rules.txt"), "forbidden\n")
	write(t, filepath.Join(root, "sub", "a.txt"), "clean\n")
	if err := os.Symlink("root", via); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{
		{root, filepath.Join(root, "rules.txt")},
		{via, filepath.Join(via, "rules.txt")},
		{root, filepath.Join(via, "rules.txt")},
		{via, filepath.Join(root, "sub", "..", "rules.txt")},
	} {
		findings, err := scanMarkers(c[0], false, []string{"forbidden"}, c[1])
		if err != nil || len(findings) != 0 {
			t.Errorf("root %s, rules %s: %+v, %v", c[0], c[1], findings, err)
		}
	}
	// A copy of the rules is not the rule file.
	write(t, filepath.Join(root, "copy.txt"), "forbidden\n")
	findings, err := scanMarkers(via, false, []string{"forbidden"}, filepath.Join(via, "rules.txt"))
	if err != nil || len(findings) != 1 {
		t.Errorf("copy: %+v, %v", findings, err)
	}
}

func TestValidateModuleRefusesWindowsNames(t *testing.T) {
	for _, bad := range []string{
		"example.com/CON", "example.com/con", "nul", "example.com/aux.go/x", "example.com/com1",
		"example.com/LPT9.txt", "example.com/prn/api", "example.com/name~1", "example.com/a~12.b",
	} {
		if validateModule(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	for _, good := range []string{
		"alpha", "example.com/team/service", "example.com/console", "example.com/com10",
		"example.com/com0", "example.com/a~b", "example.com/null", "example.com/~1x",
	} {
		if err := validateModule(good); err != nil {
			t.Errorf("%q refused: %v", good, err)
		}
	}
}
