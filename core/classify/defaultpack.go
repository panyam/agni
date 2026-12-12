package classify

import (
	_ "embed"
	"sync"

	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/internal/yamlpb"
)

//go:embed defaultpack.yaml
var defaultPackYAML []byte

var (
	defaultPackOnce sync.Once
	defaultPackLex  *configpb.NamingLexicon
)

// defaultPack is the engine's default pack, the assignments in defaultpack.yaml (agni 2414). It is
// read once, and a pack that does not read is a build fault, so it panics.
func defaultPack() *configpb.NamingLexicon {
	defaultPackOnce.Do(func() {
		var doc yaml.Node
		if err := yaml.Unmarshal(defaultPackYAML, &doc); err != nil {
			panic("classify: defaultpack.yaml does not parse: " + err.Error())
		}
		lex := &configpb.NamingLexicon{}
		if err := yamlpb.Decode(doc.Content[0], lex); err != nil {
			panic("classify: defaultpack.yaml does not read as a lexicon: " + err.Error())
		}
		defaultPackLex = lex
	})
	return defaultPackLex
}

// DefaultPack returns a copy of the engine's default pack, for a reader that shows or exports it.
func DefaultPack() *configpb.NamingLexicon {
	return proto.Clone(defaultPack()).(*configpb.NamingLexicon)
}

// packVocab is the vocabulary block the default pack's assignment of that name is written as, so the
// lexicon's vocabulary view reads the pack's patterns.
func packVocab(name string) *configpb.VocabPatterns {
	for _, a := range defaultPack().GetAssign() {
		if a.GetName() == name {
			return &configpb.VocabPatterns{Patterns: append([]string{}, a.GetMatch()...), Exclude: append([]string{}, a.GetExclude()...)}
		}
	}
	return nil
}
