// Package rulefiles reads a project's own check rules, each one written in Datalog in a YAML file,
// and compiles them into a catalog source (agni issue 1713). A project lists the files under
// `rules:` in its project.yaml, and `agni check` runs them beside the built-in rules.
//
// One file holds one rule. The match goal yields the subjects that fail, the optional domain goal
// yields every subject the rule examined, and the subjects in the domain and not in the match pass.
// So a rule with a domain states its considered set, as a built-in Datalog rule does. A rule without
// one reports failures only. docsite/content/build/check-rule.md#a-projects-own-rules is the
// authoring guide.
package rulefiles

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/query"
	"gopkg.in/yaml.v3"
)

// Def is one rule as its file declares it, before compiling. It is a value, so a host can carry the
// rules it read to the place that knows the run's vocabulary.
type Def struct {
	// Name is the rule's name within the project. The catalog shows it as `<project>/<name>`.
	Name     string `yaml:"name"`
	Severity string `yaml:"severity"` // error, warning or info; warning when empty
	Summary  string `yaml:"summary"`
	Impact   string `yaml:"impact,omitempty"`
	Remedy   string `yaml:"remedy,omitempty"`
	// Kind is what the subject is, one of net, component, pin, design or part. A design rule asks
	// about the whole design and states at most one verdict, so it names no Subject. A part rule's
	// Subject binds a part number (MPN), and it states one verdict per part number, whose finding
	// names every component carrying it (agni issue 370).
	Kind string `yaml:"kind"`
	// Match is a Datalog query whose rows are the failing subjects. Clauses written ahead of its goal
	// are visible to Domain too.
	Match string `yaml:"match"`
	// Subject names the projected variable that binds the subject, and Pin the one that binds its pin
	// on a pin-kind rule. Neither carries a leading "?". A design rule leaves Subject empty.
	Subject string `yaml:"subject"`
	Pin     string `yaml:"pin,omitempty"`
	// Message is the finding's text, with {var} replaced by that variable's value in the row.
	Message string `yaml:"message"`
	// Domain is a Datalog query whose rows are every subject the rule examined. It must project
	// Subject, and Pin when set. Empty means the rule reports failures only.
	Domain string `yaml:"domain,omitempty"`
	// Witness is a passing subject's statement, interpolated from its domain row. It is required
	// with Domain.
	Witness string `yaml:"witness,omitempty"`
	// Context names further projected variables, each shown on the finding as a context entity.
	Context []Context `yaml:"context,omitempty"`
	// StepDown lists the circuit shapes the rule declines to judge, in order (agni issue 1956). A
	// subject a step-down's query names answers not-considered with its reason, even when the match
	// says it fails, and the first step-down that names a subject gives its reason. It needs Domain.
	StepDown []StepDown `yaml:"step_down,omitempty"`

	// File is where the rule came from, for an error message. It is not read from the YAML.
	File string `yaml:"-"`
}

// StepDown is one circuit shape a rule steps down on. When is a Datalog query whose rows name the
// subjects in the shape. It sees the match's clauses, and it must project Subject, and Pin when
// set. Reason is the not-considered verdict's reason, with {var} replaced from the When row.
type StepDown struct {
	When   string `yaml:"when"`
	Reason string `yaml:"reason"`
}

// Context binds a projected variable to a context entity on every finding.
type Context struct {
	Var  string `yaml:"var"`
	Kind string `yaml:"kind"`
	Role string `yaml:"role"`
}

// kinds are the subject kinds a rule file may declare.
var kinds = []string{check.KindNet, check.KindComponent, check.KindPin, check.KindDesign, check.KindPart}

// Parse reads one rule file. An unknown key is an error, so a misspelt `domian:` cannot leave a
// rule reporting failures only without anyone noticing.
func Parse(b []byte, file string) (Def, error) {
	var d Def
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return Def{}, fmt.Errorf("%s: %w", file, err)
	}
	d.File = file
	if d.Name == "" {
		d.Name = strings.TrimSuffix(strings.TrimSuffix(path.Base(file), ".yaml"), ".yml")
	}
	switch {
	case d.Match == "":
		return Def{}, fmt.Errorf("%s: rule %s has no match", file, d.Name)
	case !slices.Contains(kinds, d.Kind):
		return Def{}, fmt.Errorf("%s: rule %s has kind %q, want net, component, pin, design or part", file, d.Name, d.Kind)
	case d.Kind == check.KindDesign && d.Subject != "":
		return Def{}, fmt.Errorf("%s: rule %s has kind design, whose subject is the design itself, so it names no subject variable", file, d.Name)
	case d.Kind != check.KindDesign && d.Subject == "":
		return Def{}, fmt.Errorf("%s: rule %s names no subject variable", file, d.Name)
	case d.Pin != "" && d.Kind != check.KindPin:
		return Def{}, fmt.Errorf("%s: rule %s names a pin variable, and only a pin rule has a pin", file, d.Name)
	case d.Domain != "" && d.Witness == "":
		return Def{}, fmt.Errorf("%s: rule %s declares a domain and no witness, so a passing subject would have nothing to say", file, d.Name)
	case d.Domain == "" && d.Witness != "":
		return Def{}, fmt.Errorf("%s: rule %s has a witness and no domain, and only a domain yields passing subjects", file, d.Name)
	case len(d.StepDown) > 0 && d.Domain == "":
		return Def{}, fmt.Errorf("%s: rule %s has a step_down and no domain, and a rule that states no considered set has nothing to step down from", file, d.Name)
	}
	for i, sd := range d.StepDown {
		if strings.TrimSpace(sd.When) == "" || strings.TrimSpace(sd.Reason) == "" {
			return Def{}, fmt.Errorf("%s: rule %s: step_down %d needs both when and reason", file, d.Name, i+1)
		}
	}
	if !slices.Contains([]string{"", "error", "warning", "info"}, d.Severity) {
		return Def{}, fmt.Errorf("%s: rule %s has severity %q, want error, warning or info", file, d.Name, d.Severity)
	}
	return d, nil
}

// Read parses every `.yaml` and `.yml` file at the top of fsys, in name order. Two files naming one
// rule are an error.
func Read(fsys fs.FS) ([]Def, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if n := e.Name(); !e.IsDir() && (strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".yml")) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var out []Def
	seen := map[string]string{}
	for _, n := range names {
		b, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		d, err := Parse(b, n)
		if err != nil {
			return nil, err
		}
		if prev, dup := seen[d.Name]; dup {
			return nil, fmt.Errorf("%s and %s both define rule %s", prev, n, d.Name)
		}
		seen[d.Name] = n
		out = append(out, d)
	}
	return out, nil
}

// Compile turns d into a check.Rule over reg. The catalog shows it under its source, as
// `<source>/<name>`. reg is the run's vocabulary,
// so the rule can call the project's library. A relation the vocabulary lacks, a subject the goal
// does not project or a domain that does not key like the match is an error naming the file.
func Compile(d Def, reg *facts.Registry) (*check.Rule, error) {
	q, err := query.Parse(d.Match)
	if err != nil {
		return nil, fmt.Errorf("%s: match: %w", d.File, err)
	}
	fq := query.FindingQuery{
		Rule: check.Rule{
			Name:     d.Name,
			Severity: d.Severity,
			Summary:  d.Summary,
			Impact:   d.Impact,
			Remedy:   d.Remedy,
			Reads:    query.ReadsFrom(reg, q),
		},
		Query:      q,
		Vocabulary: reg,
		Kind:       d.Kind,
		SubjectVar: d.Subject,
		PinVar:     d.Pin,
		Message:    d.Message,
	}
	if fq.Rule.Severity == "" {
		fq.Rule.Severity = "warning"
	}
	for _, c := range d.Context {
		fq.ContextVars = append(fq.ContextVars, query.ContextVar{Var: c.Var, Kind: c.Kind, Role: c.Role})
	}
	if d.Domain != "" {
		dq, err := query.Parse(d.Domain)
		if err != nil {
			return nil, fmt.Errorf("%s: domain: %w", d.File, err)
		}
		// The domain sees the match's clauses, so a helper relation is written once.
		dq.Rules = append(slices.Clone(q.Rules), dq.Rules...)
		fq.Domain = &query.Domain{Query: dq, Witness: d.Witness}
		for _, r := range query.ReadsFrom(reg, dq) {
			if !slices.Contains(fq.Rule.Reads, r) {
				fq.Rule.Reads = append(fq.Rule.Reads, r)
			}
		}
	}
	// A step-down sees the match's clauses too, so a project defines a shape once and both reads
	// it. Its reads stay out of Reads, since a shape it cannot read only leaves a subject judged.
	for i, sd := range d.StepDown {
		sq, err := query.Parse(sd.When)
		if err != nil {
			return nil, fmt.Errorf("%s: step_down %d: %w", d.File, i+1, err)
		}
		sq.Rules = append(slices.Clone(q.Rules), sq.Rules...)
		fq.StepDowns = append(fq.StepDowns, query.StepDown{Query: sq, Reason: sd.Reason})
	}
	r, err := query.RuleFromQuery(fq)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", d.File, err)
	}
	return r, nil
}

// Source compiles every def into one catalog source named source. It stops at the first rule that
// does not compile, so a run never goes ahead with one of a project's rules quietly missing.
func Source(defs []Def, reg *facts.Registry, source string) (check.RuleSource, error) {
	var rules []*check.Rule
	for _, d := range defs {
		r, err := Compile(d, reg)
		if err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return check.NewSource(source, rules), nil
}
