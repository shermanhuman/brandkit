package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shermanhuman/brandkit/internal/brand"
)

// TestExtraColors: a name under com.mapleset.daisyui's extraColors is
// written as --color-<name> in both theme forms, with each theme's own
// value, so a page can read a colour DaisyUI has no role for.
func TestExtraColors(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "base")
	if err := os.CopyFS(dir, os.DirFS(fixtureDir("base"))); err != nil {
		t.Fatal(err)
	}
	sem := filepath.Join(dir, "tokens", "semantic.tokens.json")
	data, err := os.ReadFile(sem)
	if err != nil {
		t.Fatal(err)
	}
	old := `"radius-selector": "{radius.selector}",`
	if !strings.Contains(string(data), old) {
		t.Fatalf("fixture lacks %q", old)
	}
	data = []byte(strings.Replace(string(data), old, `"extraColors": {"tag-warm": "{color.accent}", "tag-cool": "{color.info}"},
      `+old, 1))
	if err := os.WriteFile(sem, data, 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := brand.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := DaisyThemes(b, "hex")
	if err != nil {
		t.Fatal(err)
	}
	plugin, err := DaisyPlugin(b, "hex")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, th := range b.Themes {
		dt, err := DaisyVars(th, "hex")
		if err != nil {
			t.Fatal(err)
		}
		vars := map[string]string{}
		for _, d := range dt.Vars {
			vars[d.Name] = d.Value
		}
		for name, role := range map[string]string{"tag-warm": "accent", "tag-cool": "info"} {
			got, want := vars["color-"+name], vars["color-"+role]
			if want == "" || got != want {
				t.Errorf("theme %s: --color-%s is %q, want %s's %q", th.Name, name, got, role, want)
			}
			decl := "--color-" + name + ": " + want + ";"
			seen[decl] = true
			// Each theme's block, in each form, carries its own value.
			for form, css := range map[string]string{"plain": string(plain), "plugin": string(plugin)} {
				block := themeBlock(css, th.Config.DaisyUI)
				if !strings.Contains(block, decl) {
					t.Errorf("%s form, theme %s: no %q in\n%s", form, th.Name, decl, block)
				}
			}
		}
	}
	if len(seen) < 3 {
		t.Errorf("the themes' extra colours should differ, got %v", seen)
	}
}

// themeBlock is the CSS block that names a DaisyUI theme, in either form.
func themeBlock(css, name string) string {
	for _, marker := range []string{`[data-theme="` + name + `"]`, `name: "` + name + `";`} {
		if i := strings.Index(css, marker); i >= 0 {
			rest := css[i:]
			if j := strings.Index(rest, "}"); j >= 0 {
				return rest[:j]
			}
		}
	}
	return ""
}
