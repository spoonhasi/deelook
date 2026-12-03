package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// THIRD_PARTY_NOTICES.md must name every Go module the three builds link,
// at the version they link, and the npm packages it names at the versions
// package-lock.json holds: run ./notices.sh when a dependency changes.
func TestNotices(t *testing.T) {
	b, err := os.ReadFile("THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	// "## path version" outside the license texts
	var sections []string
	inText := false
	for _, line := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(line, "````"):
			inText = !inText
		case !inText && strings.HasPrefix(line, "## "):
			sections = append(sections, strings.TrimPrefix(line, "## "))
		}
	}

	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command to list the linked modules")
	}
	var linked []string
	for _, target := range []string{"windows/amd64", "linux/386", "linux/arm"} {
		goos, goarch, _ := strings.Cut(target, "/")
		cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v", target, err)
		}
		for _, m := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if m = strings.TrimSpace(m); m != "" && !slices.Contains(linked, m) {
				linked = append(linked, m)
			}
		}
	}
	goModule := regexp.MustCompile(`^[a-z0-9.-]+\.[a-z]+/\S+ v\S+$`)
	var listed []string
	for _, s := range sections {
		if goModule.MatchString(s) {
			listed = append(listed, s)
		}
	}
	slices.Sort(linked)
	slices.Sort(listed)
	if !slices.Equal(linked, listed) {
		t.Errorf("THIRD_PARTY_NOTICES.md lists the Go modules\n  %q\nbut the builds link\n  %q\nrun ./notices.sh", listed, linked)
	}

	var lock struct {
		Packages map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	lb, err := os.ReadFile("web/package-lock.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(lb, &lock); err != nil {
		t.Fatal(err)
	}
	npm := 0
	for _, s := range sections {
		name, ver, ok := strings.Cut(s, " ")
		if !ok || goModule.MatchString(s) || strings.Contains(s, "Go ") {
			continue
		}
		npm++
		if got := lock.Packages["node_modules/"+name].Version; got != ver {
			t.Errorf("THIRD_PARTY_NOTICES.md has %s %s, package-lock.json %q: run ./notices.sh", name, ver, got)
		}
	}
	if npm == 0 {
		t.Error("THIRD_PARTY_NOTICES.md lists no npm package (the page bundles at least svelte)")
	}
}
