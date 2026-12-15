package service_test

import (
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// ApplyingProject picks the project the project.yaml declares when it applies the rule set, else the
// first by name that applies it, else none (agni issues 2599, 2603).
func TestApplyingProject(t *testing.T) {
	p := func(id string, sets ...string) *webapi.Project {
		return &webapi.Project{Name: service.ProjectName(id), DefaultRuleSets: sets}
	}
	all := []*webapi.Project{p("zed", "rulesets/g"), p("gateway", "rulesets/g"), p("bbb", "rulesets/g"), p("aaa", "rulesets/other")}
	cases := []struct{ set, id, want string }{
		{"rulesets/g", "gateway", "projects/gateway"},
		{"rulesets/g", "aaa", "projects/bbb"},
		{"rulesets/g", "", "projects/bbb"},
		{"rulesets/none", "gateway", ""},
	}
	for _, c := range cases {
		if got := service.ApplyingProject(all, c.set, c.id); got != c.want {
			t.Errorf("ApplyingProject(%s, %q) = %q; want %q", c.set, c.id, got, c.want)
		}
	}
}
