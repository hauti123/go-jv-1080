package jv1080

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestParamDocsCoverAllParams verifies that doc/param-docs.md has one entry
// per parameter of ListParams (tone parameters documented once as tone/1).
func TestParamDocsCoverAllParams(t *testing.T) {
	data, err := os.ReadFile("../../doc/param-docs.md")
	if err != nil {
		t.Fatal(err)
	}
	docKeys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^# (patch/temp/\S+)$`).FindAllStringSubmatch(string(data), -1) {
		docKeys[m[1]] = true
	}
	if len(docKeys) == 0 {
		t.Fatal("no parameter entries found in doc/param-docs.md")
	}
	for _, p := range ListParams() {
		key := regexp.MustCompile(`(patch/temp/tone/)\d+/`).ReplaceAllString(p.Key, "${1}1/")
		if !docKeys[key] {
			t.Errorf("parameter %q has no entry in doc/param-docs.md", key)
		}
	}
	// every doc entry should correspond to a known parameter
	known := map[string]bool{}
	for _, p := range ListParams() {
		known[regexp.MustCompile(`(patch/temp/tone/)\d+/`).ReplaceAllString(p.Key, "${1}1/")] = true
	}
	for k := range docKeys {
		if !known[k] && !strings.HasPrefix(k, "patch/temp/") {
			t.Errorf("doc entry %q is not a parameter key", k)
		}
		if !known[k] {
			t.Errorf("doc entry %q does not match any parameter", k)
		}
	}
}
