package corpus

import (
	"testing"
	"testing/fstest"
)

// A corpus maps each part it knows to its datasheet, matching part numbers as the corpus does, and
// a corpus without the file maps none (agni issue 1207).
func TestReadParts(t *testing.T) {
	got, err := ReadParts(fstest.MapFS{PartsFile: {Data: []byte(`{"parts":[{"mpn":"lm1117 ","document":"mount://datasheets/ti/LM1117.pdf"}]}`)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["LM1117"] != "mount://datasheets/ti/LM1117.pdf" {
		t.Errorf("parts = %v, want LM1117 alone", got)
	}
	if none, err := ReadParts(fstest.MapFS{}); err != nil || len(none) != 0 {
		t.Errorf("no file: %v, %v, want an empty map", none, err)
	}
	for name, body := range map[string]string{
		"no document": `{"parts":[{"mpn":"LM1117"}]}`,
		"twice":       `{"parts":[{"mpn":"LM1117","document":"a"},{"mpn":"lm1117","document":"b"}]}`,
		"not json":    `parts:`,
	} {
		if _, err := ReadParts(fstest.MapFS{PartsFile: {Data: []byte(body)}}); err == nil {
			t.Errorf("%s: read, want an error", name)
		}
	}
}
