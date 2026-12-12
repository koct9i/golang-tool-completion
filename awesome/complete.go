package awesome

import (
	"fmt"
	"strings"
	"unicode"
)

const minSubstringLen = 3

func CompleteKnownPackages(results map[string]string, prefix, packages, defaultDescription string, shallow bool) {
	index := 0
	for line := range strings.Lines(packages) {
		index++
		if tail, found := strings.CutPrefix(line, prefix); found {
			tail, _ = strings.CutSuffix(tail, "\n")
			var desc string
			if tail, desc, found = cutDesc(tail); !found {
				desc = fmt.Sprintf("%s #%v", defaultDescription, index)
			}
			if word, _, found := strings.Cut(tail, "/"); found && shallow {
				if _, found := results[prefix+word+"/"]; !found {
					results[prefix+word+"/"] = desc
				}
			} else {
				if !strings.Contains(tail, "@") {
					tail += "@"
				}
				results[prefix+tail] = desc
			}
		}
		if len(prefix) >= minSubstringLen && strings.Contains(line, prefix) {
			pkg, _ := strings.CutSuffix(line, "\n")
			pkg, desc, found := cutDesc(pkg)
			if !found {
				desc = fmt.Sprintf("%s #%v", defaultDescription, index)
			}
			_, tail, _ := strings.Cut(pkg, "/")
			if strings.Contains("/"+tail, prefix) {
				if !strings.Contains(pkg, "@") {
					pkg += "@"
				}
				results[pkg] = desc
			}
		}
	}
}

func cutDesc(s string) (pkg, desc string, found bool) {
	if i := strings.IndexFunc(s, unicode.IsSpace); i >= 0 {
		return s[:i], strings.TrimSpace(s[i:]), true
	}
	return s, "", false
}
