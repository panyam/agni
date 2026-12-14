package corpus

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"

	"github.com/panyam/agni/core/param"
)

// PartsFile names the corpus file that says which datasheet documents each part (agni issue 1207).
// A part with no published spec is resolved from that document's doc-IR, so the corpus needs to
// know the document before anyone has written a spec. It is JSON, like the index, so param's
// corpus walk never reads it as a PartSpec.
const PartsFile = "parts.json"

// partsDoc is the file's shape: {"parts": [{"mpn": "LM1117", "document": "mount://datasheets/ti/LM1117.pdf"}]}.
type partsDoc struct {
	Parts []struct {
		MPN      string `json:"mpn"`
		Document string `json:"document"`
	} `json:"parts"`
}

// ReadParts returns the document for each part the corpus's parts.json names, keyed by
// param.MPNKey. A corpus with no parts.json names none, which is not an error. An entry with no
// part number or no document, and a part named twice, fail the read with the entry named.
func ReadParts(corpus fs.FS) (map[string]string, error) {
	data, err := fs.ReadFile(corpus, PartsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var doc partsDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", PartsFile, err)
	}
	out := make(map[string]string, len(doc.Parts))
	for i, p := range doc.Parts {
		k := param.MPNKey(p.MPN)
		if k == "" || p.Document == "" {
			return nil, fmt.Errorf("%s: entry %d needs both an mpn and a document", PartsFile, i)
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("%s: %s is named twice", PartsFile, p.MPN)
		}
		out[k] = p.Document
	}
	return out, nil
}
