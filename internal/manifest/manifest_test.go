package manifest

import (
	"strings"
	"testing"
)

func TestDecodeManifest(t *testing.T) {
	got, err := Decode(strings.NewReader("actions:\n  FindUser:\n    name: catalog.find_user\n    errors:\n      - is: ErrNotFound\n        kind: NotFound\n        message: Not found\n"))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Actions["FindUser"].Name != "catalog.find_user" || len(got.Actions["FindUser"].Errors) != 1 {
		t.Fatalf("Decode() = %#v", got)
	}
}

func TestDecodeRejectsInvalidRulesAndUnknownFields(t *testing.T) {
	for _, input := range []string{
		"actions:\n  Find:\n    errors:\n      - kind: NotFound\n        message: no\n",
		"actions:\n  Find:\n    extra: true\n",
		"actions:\n  Find:\n    errors:\n      - is: ErrNotFound\n        as: '*ValidationError'\n        kind: NotFound\n        message: no\n",
	} {
		if _, err := Decode(strings.NewReader(input)); err == nil {
			t.Errorf("Decode(%q) unexpectedly succeeded", input)
		}
	}
}
