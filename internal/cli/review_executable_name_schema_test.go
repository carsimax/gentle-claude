package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

// collect walks a schema and returns every subschema that constrains a gentle executable command.
func collect(v any, out *[]map[string]any) {
	switch t := v.(type) {
	case map[string]any:
		if p, ok := t["pattern"].(string); ok && strings.Contains(p, "gentle-") && strings.Contains(p, "review") {
			*out = append(*out, map[string]any{"type": "string", "pattern": p})
		}
		if e, ok := t["enum"].([]any); ok {
			for _, x := range e {
				if s, ok := x.(string); ok && strings.HasPrefix(s, "gentle-") && strings.Contains(s, " review ") {
					*out = append(*out, map[string]any{"enum": e})
					break
				}
			}
		}
		for _, c := range t {
			collect(c, out)
		}
	case []any:
		for _, c := range t {
			collect(c, out)
		}
	}
}

var verbRe = regexp.MustCompile(`review ([a-z][a-z-]+)`)

func sample(sub map[string]any, prefix string) string {
	if e, ok := sub["enum"].([]any); ok {
		s := e[0].(string)
		return prefix + s[strings.Index(s, " review "):]
	}
	p := sub["pattern"].(string)
	switch {
	case strings.Contains(p, "capture-unachievable"):
		return prefix + " review capture-unachievable --x"
	case strings.Contains(p, "start --contract gentle-ai\\.review-integration/v2"):
		return prefix + " review start --contract gentle-ai.review-integration/v2 --t=1 --consent declined"
	case strings.Contains(p, "review start .* --consent"):
		return prefix + " review start --x --consent declined"
	default:
		if m := verbRe.FindStringSubmatch(p); m != nil {
			return prefix + " review " + m[1] + " --contract=x"
		}
		return prefix + " review start --contract=x"
	}
}

func TestReviewCommandSchemasAcceptBothNamesOnly(t *testing.T) {
	root := "../../contracts/review-integration"
	files, _ := filepath.Glob(filepath.Join(root, "v*/schemas/*.schema.json"))
	total := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		var subs []map[string]any
		collect(doc, &subs)
		for i, sub := range subs {
			c := jsonschema.NewCompiler()
			if err := c.AddResource("p.json", sub); err != nil {
				t.Fatal(err)
			}
			sch, err := c.Compile("p.json")
			if err != nil {
				t.Fatalf("%s #%d compile: %v", f, i, err)
			}
			for prefix, want := range map[string]bool{"gentle-claude": true, "gentle-ai": true, "gentle-bogus": false, "xgentle-claude": false, "gentle-claudex": false, "gentle-ai-x": false, "/usr/bin/gentle-claude": false} {
				in := sample(sub, prefix)
				got := sch.Validate(in) == nil
				if got != want {
					t.Errorf("%s #%d %v: %q valid=%v want %v", filepath.Base(f), i, sub, in, got, want)
				}
			}
			total++
		}
	}
	t.Logf("checked %d command constraints in %d files", total, len(files))
	if total == 0 {
		t.Fatal("no command constraints found")
	}
}
