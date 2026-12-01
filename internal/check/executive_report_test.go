package check

import (
	"os"
	"strings"
	"testing"
)

const reportDir = "../../skills/executive-report/"

func readReport(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(reportDir + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestExecutiveReportSkill(t *testing.T) {
	skill := readReport(t, "SKILL.md")

	t.Run("given the skill, when reading its header, then it is named after its folder", func(t *testing.T) {
		if !strings.Contains(skill, "\nname: executive-report\n") {
			t.Fatal("name line is missing")
		}
	})

	t.Run("given the skill, when reading its rules, then it states the score bands, the coverage bar and the no numbers stop", func(t *testing.T) {
		for _, want := range []string{
			"9 to 10", "7 to 8.9", "5 to 6.9", "below 5",
			"90%", "never a strength",
			"no page",
			"~horas", "~1 a 3 dias", "~1 semana ou mais",
			"looks bad but is actually fine",
			"humanizer", "artifact-design", "two to four words",
		} {
			if !strings.Contains(skill, want) {
				t.Errorf("missing %q", want)
			}
		}
	})

	t.Run("given the skill, when reading its inputs, then it accepts the technical audit, an infra scan and an audit in the conversation", func(t *testing.T) {
		for _, want := range []string{"TECH_DEBT_AUDIT.md", "checkov", "trivy", "in the conversation"} {
			if !strings.Contains(skill, want) {
				t.Errorf("missing %q", want)
			}
		}
	})
}

func TestExecutiveReportTemplate(t *testing.T) {
	tmpl := readReport(t, "template.html")

	t.Run("given the template, when reading its sections, then every section of the approved model is there in Portuguese", func(t *testing.T) {
		for _, want := range []string{
			"Por que dá para confiar nessa nota", "Pontos de melhoria",
			"O que acontece", "Impacto", "Solução", "Esforço",
			"O que já está forte", "Recomendação", "Base:",
		} {
			if !strings.Contains(tmpl, want) {
				t.Errorf("missing %q", want)
			}
		}
	})

	t.Run("given the template, when reading its styles, then it keeps the light and dark tokens, the side gutter and the phone breakpoint", func(t *testing.T) {
		for _, want := range []string{
			`@media (prefers-color-scheme: dark){:root:not([data-theme="light"])`,
			`:root[data-theme="dark"]`,
			"padding-left:max(16px,env(safe-area-inset-left,0px))",
			"padding-right:max(16px,env(safe-area-inset-right,0px))",
			"@media (max-width:480px)",
			`<meta name="claude:viewport-fit-sides" content="cover">`,
		} {
			if !strings.Contains(tmpl, want) {
				t.Errorf("missing %q", want)
			}
		}
	})

	t.Run("given the template, when reading it as a page body, then it has no document skeleton and no comments", func(t *testing.T) {
		for _, banned := range []string{"<!doctype", "<!DOCTYPE", "<html", "<body", "<!--", "/*"} {
			if strings.Contains(tmpl, banned) {
				t.Errorf("found %q", banned)
			}
		}
	})
}
