// Package archtest enforces the dependency rules of AGENTS.md.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	root   = "../.."
	module = "configgen"
)

// allowed lists, per component directory, the project directories it may import.
var allowed = map[string][]string{
	"core":        {"core"},        // INV COR-1
	"app":         {"app", "core"}, // INV APP-1
	"adapters":    {"adapters", "app", "core"},
	"engines":     {"engines", "app", "core"},
	"clients/cli": {"clients/cli", "app", "core", "adapters", "engines"},
}

// dependencyFree components use no third-party modules.
var dependencyFree = []string{"core", "app"}

// forbiddenInCore keeps files, network and logging out of the core.
var forbiddenInCore = []string{"io/ioutil", "log", "log/slog", "net", "net/http", "os", "os/exec"} // INV COR-1

// coreModules may be linked only by the Android build module.
var coreModules = []string{"github.com/sagernet/sing-box", "github.com/xtls/xray-core"}

func within(path, dir string) bool { return path == dir || strings.HasPrefix(path, dir+"/") }

func check(file, imp string) string {
	for _, m := range coreModules {
		if within(imp, m) && !within(file, "clients/android") {
			return "proxy core packages are allowed only in clients/android"
		}
	}
	for component, deps := range allowed {
		if !within(file, component) {
			continue
		}
		if component == "core" && !strings.HasSuffix(file, "_test.go") && slices.Contains(forbiddenInCore, imp) {
			return "core does no I/O and no logging"
		}
		if local, ok := strings.CutPrefix(imp, module+"/"); ok {
			if !slices.ContainsFunc(deps, func(d string) bool { return within(local, d) }) {
				return component + " may not import " + local
			}
			return ""
		}
		first, _, _ := strings.Cut(imp, "/")
		if strings.Contains(first, ".") && slices.Contains(dependencyFree, component) {
			return component + " takes no third-party dependencies"
		}
	}
	return ""
}

func TestDependencyRules(t *testing.T) {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		for _, spec := range f.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if msg := check(rel, imp); msg != "" {
				t.Errorf("%s imports %q: %s", rel, imp, msg)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		file, imp string
		ok        bool
	}{
		{"core/parse/a.go", "net/netip", true},
		{"core/parse/a.go", "os", false},
		{"core/parse/a.go", "configgen/app", false},
		{"app/a.go", "configgen/core/model", true},
		{"app/a.go", "gopkg.in/yaml.v3", false},
		{"adapters/dns/a.go", "configgen/engines/execxray", false},
		{"engines/execxray/a.go", "github.com/xtls/xray-core/core", false},
	}
	for _, c := range cases {
		if got := check(c.file, c.imp) == ""; got != c.ok {
			t.Errorf("check(%q, %q) ok = %v, want %v", c.file, c.imp, got, c.ok)
		}
	}
}
