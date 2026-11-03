package feature

import (
	"strings"

	"github.com/geoct826/govig/graphql"
)

//go:generate go run ./wiregen

func Schema() string {
	parts := []string{strings.TrimSpace(graphql.Schema)}
	var exts []string
	for _, slice := range schemaSlices() {
		defs, ext := splitExtends(slice)
		if defs != "" {
			parts = append(parts, defs)
		}
		if ext != "" {
			exts = append(exts, ext)
		}
	}
	return strings.Join(append(parts, exts...), "\n\n")
}

// splitExtends moves extend blocks after type definitions so a slice that
// only extends Mutation can be listed before the slice that declares it.
// shortcut: braces inside strings or comments are not ignored, feature schemas do not put braces in descriptions
func splitExtends(src string) (defs, exts string) {
	var defb, extb strings.Builder
	depth := 0
	extending := false
	for i := 0; i < len(src); i++ {
		if depth == 0 && !extending && startsExtend(src[i:]) {
			extending = true
		}
		ch := src[i]
		if extending {
			extb.WriteByte(ch)
		} else {
			defb.WriteByte(ch)
		}
		switch ch {
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
			if extending && depth == 0 {
				extending = false
			}
		}
	}
	return strings.TrimSpace(defb.String()), strings.TrimSpace(extb.String())
}

func startsExtend(s string) bool {
	s = strings.TrimLeft(s, " \t\r\n")
	return strings.HasPrefix(s, "extend type") || strings.HasPrefix(s, "extend schema")
}
