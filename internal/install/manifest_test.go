package install

import (
	"os"
	"regexp"
	"testing"
)

var fullCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

func TestRepositoryManifest(t *testing.T) {
	raw, err := os.ReadFile("../../deps.toml")
	if err != nil {
		t.Fatal(err)
	}
	deps, err := parseManifest(raw)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("given the repository manifest, when looking for tech-debt-audit, then it is a skill of the whole community repository pinned to a full commit", func(t *testing.T) {
		var found *Dependency
		for i := range deps {
			if deps[i].Name == "tech-debt-audit" {
				found = &deps[i]
			}
		}
		if found == nil {
			t.Fatal("tech-debt-audit is not pinned")
		}
		if found.Kind != kindSkill || found.Repository != "ksimback/tech-debt-skill" || found.Path != "." {
			t.Errorf("unexpected %+v", *found)
		}
		if !fullCommit.MatchString(found.Commit) {
			t.Errorf("commit %q is not a full hash", found.Commit)
		}
	})

	t.Run("given the repository manifest, when listing the skills, then every one is pinned to a full commit", func(t *testing.T) {
		for _, d := range deps {
			if d.Kind == kindSkill && !fullCommit.MatchString(d.Commit) {
				t.Errorf("%s: commit %q is not a full hash", d.Name, d.Commit)
			}
		}
	})
}
