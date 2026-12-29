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
	// Git checks out this document with CRLF line endings on Windows.
	// Normalize them before applying the line-anchored heading regexp.
	docText := strings.ReplaceAll(string(data), "\r\n", "\n")
	docKeys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^# (patch/temp/\S+)$`).FindAllStringSubmatch(docText, -1) {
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
		if !known[k] {
			// envelope block keys (e.g. patch/temp/tone/1/pitch) document
			// a group of parameters, not a single one
			block := false
			for pk := range known {
				if strings.HasPrefix(pk, k+"/") {
					block = true
					break
				}
			}
			if !block {
				t.Errorf("doc entry %q does not match any parameter", k)
			}
		}
	}
}
