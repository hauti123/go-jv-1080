package gui

import (
	"os"
	"regexp"
	"strings"
)

// LoadParamDocs parses a parameter documentation file (see
// doc/param-docs.md) into a map from parameter key to description text.
// The file has one "# <key>" section per parameter; the section body is
// the description.
func LoadParamDocs(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	docs := map[string]string{}
	headRe := regexp.MustCompile(`(?m)^# (\S+)\s*$`)
	locs := headRe.FindAllStringSubmatchIndex(string(data), -1)
	for i, loc := range locs {
		key := string(data[loc[2]:loc[3]])
		start := loc[1]
		end := len(data)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		docs[key] = strings.TrimSpace(string(data[start:end]))
	}
	return docs, nil
}

// toneKeyRe matches the tone number in a parameter key.
var toneKeyRe = regexp.MustCompile(`(patch/temp/tone/)\d+(/)`)

// LookupParamDoc returns the description for a widget parameter key.
// Tone parameters are documented once as tone 1, so patch/temp/tone/N/...
// is normalized to patch/temp/tone/1/... before the lookup.
func LookupParamDoc(docs map[string]string, key string) (string, bool) {
	if docs == nil {
		return "", false
	}
	k := toneKeyRe.ReplaceAllString(key, "${1}1${2}")
	d, ok := docs[k]
	return d, ok
}
