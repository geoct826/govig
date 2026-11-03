package service

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// RootFields returns the GraphQL root field names selected by the named
// operation, or by the sole anonymous operation when operationName is empty.
// Fragment spreads at the root are expanded. Nested selections are ignored.
func RootFields(query, operationName string) ([]string, error) {
	ops, frags, err := parseExecutable(query)
	if err != nil {
		return nil, err
	}
	op, err := pickOperation(ops, operationName)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var fields []string
	var walk func([]selection) error
	walk = func(sels []selection) error {
		for _, sel := range sels {
			switch sel.kind {
			case selField:
				if !seen[sel.name] {
					seen[sel.name] = true
					fields = append(fields, sel.name)
				}
			case selFrag:
				frag, ok := frags[sel.name]
				if !ok {
					return fmt.Errorf("unknown fragment %s", sel.name)
				}
				if err := walk(frag); err != nil {
					return err
				}
			case selInline:
				if err := walk(sel.kids); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(op); err != nil {
		return nil, err
	}
	return fields, nil
}

type selKind int

const (
	selField selKind = iota
	selFrag
	selInline
)

type selection struct {
	kind selKind
	name string
	kids []selection
}

type scanner struct {
	s   string
	i   int
	err error
}

func parseExecutable(query string) (ops map[string][]selection, frags map[string][]selection, err error) {
	sc := &scanner{s: query}
	ops = map[string][]selection{}
	frags = map[string][]selection{}
	anon := 0
	for {
		sc.skipIgnored()
		if sc.eof() {
			break
		}
		switch {
		case sc.peekIdent("fragment"):
			sc.ident()
			name := sc.ident()
			if name == "" {
				return nil, nil, fmt.Errorf("fragment name required")
			}
			sc.skipIgnored()
			if sc.peekIdent("on") {
				sc.ident()
				_ = sc.ident()
			}
			sels, err := sc.selectionSet()
			if err != nil {
				return nil, nil, err
			}
			frags[name] = sels
		case sc.peekIdent("query"), sc.peekIdent("mutation"), sc.peekIdent("subscription"):
			sc.ident()
			sc.skipIgnored()
			name := ""
			if isIdentStart(sc.peekRune()) {
				name = sc.ident()
			}
			sc.skipIgnored()
			if sc.peekByte('(') {
				if err := sc.skipBalanced('(', ')'); err != nil {
					return nil, nil, err
				}
			}
			sc.skipIgnored()
			if sc.peekByte('@') {
				if err := sc.skipDirectives(); err != nil {
					return nil, nil, err
				}
			}
			sels, err := sc.selectionSet()
			if err != nil {
				return nil, nil, err
			}
			if name == "" {
				anon++
				name = fmt.Sprintf("#anon%d", anon)
			}
			ops[name] = sels
		case sc.peekByte('{'):
			sels, err := sc.selectionSet()
			if err != nil {
				return nil, nil, err
			}
			anon++
			ops[fmt.Sprintf("#anon%d", anon)] = sels
		default:
			return nil, nil, fmt.Errorf("unexpected graphql token")
		}
	}
	if sc.err != nil {
		return nil, nil, sc.err
	}
	return ops, frags, nil
}

func pickOperation(ops map[string][]selection, operationName string) ([]selection, error) {
	if operationName != "" {
		sels, ok := ops[operationName]
		if !ok {
			return nil, fmt.Errorf("unknown operation %s", operationName)
		}
		return sels, nil
	}
	if len(ops) == 1 {
		for _, sels := range ops {
			return sels, nil
		}
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("no operation")
	}
	return nil, fmt.Errorf("operationName required")
}

func (sc *scanner) selectionSet() ([]selection, error) {
	sc.skipIgnored()
	if !sc.consumeByte('{') {
		return nil, fmt.Errorf("expected selection set")
	}
	var out []selection
	for {
		sc.skipIgnored()
		if sc.consumeByte('}') {
			return out, nil
		}
		if sc.eof() {
			return nil, fmt.Errorf("unterminated selection set")
		}
		if sc.consumeString("...") {
			sc.skipIgnored()
			if sc.peekIdent("on") {
				sc.ident()
				_ = sc.ident()
				sc.skipIgnored()
				if sc.peekByte('@') {
					if err := sc.skipDirectives(); err != nil {
						return nil, err
					}
				}
				kids, err := sc.selectionSet()
				if err != nil {
					return nil, err
				}
				out = append(out, selection{kind: selInline, kids: kids})
				continue
			}
			name := sc.ident()
			if name == "" {
				return nil, fmt.Errorf("fragment spread name required")
			}
			sc.skipIgnored()
			if sc.peekByte('@') {
				if err := sc.skipDirectives(); err != nil {
					return nil, err
				}
			}
			out = append(out, selection{kind: selFrag, name: name})
			continue
		}
		nameOrAlias := sc.ident()
		if nameOrAlias == "" {
			return nil, fmt.Errorf("field name required")
		}
		sc.skipIgnored()
		name := nameOrAlias
		if sc.consumeByte(':') {
			sc.skipIgnored()
			name = sc.ident()
			if name == "" {
				return nil, fmt.Errorf("aliased field name required")
			}
			sc.skipIgnored()
		}
		if sc.peekByte('(') {
			if err := sc.skipBalanced('(', ')'); err != nil {
				return nil, err
			}
			sc.skipIgnored()
		}
		if sc.peekByte('@') {
			if err := sc.skipDirectives(); err != nil {
				return nil, err
			}
		}
		if sc.peekByte('{') {
			if err := sc.skipBalanced('{', '}'); err != nil {
				return nil, err
			}
		}
		out = append(out, selection{kind: selField, name: name})
	}
}

func (sc *scanner) skipDirectives() error {
	for sc.peekByte('@') {
		sc.i++
		if sc.ident() == "" {
			return fmt.Errorf("directive name required")
		}
		sc.skipIgnored()
		if sc.peekByte('(') {
			if err := sc.skipBalanced('(', ')'); err != nil {
				return err
			}
			sc.skipIgnored()
		}
	}
	return nil
}

func (sc *scanner) skipBalanced(open, close byte) error {
	if !sc.consumeByte(open) {
		return fmt.Errorf("expected %q", open)
	}
	depth := 1
	for depth > 0 {
		if sc.eof() {
			return fmt.Errorf("unterminated %q", open)
		}
		switch sc.s[sc.i] {
		case '"':
			sc.skipString()
		case open:
			depth++
			sc.i++
		case close:
			depth--
			sc.i++
		default:
			sc.i++
		}
	}
	return nil
}

func (sc *scanner) skipString() {
	sc.i++ // opening quote
	for !sc.eof() {
		ch := sc.s[sc.i]
		sc.i++
		if ch == '\\' && !sc.eof() {
			sc.i++
			continue
		}
		if ch == '"' {
			return
		}
	}
}

func (sc *scanner) skipIgnored() {
	for !sc.eof() {
		r, size := utf8.DecodeRuneInString(sc.s[sc.i:])
		if unicode.IsSpace(r) {
			sc.i += size
			continue
		}
		if r == '#' {
			sc.i += size
			for !sc.eof() && sc.s[sc.i] != '\n' {
				sc.i++
			}
			continue
		}
		if strings.HasPrefix(sc.s[sc.i:], `"""`) {
			sc.i += 3
			if i := strings.Index(sc.s[sc.i:], `"""`); i >= 0 {
				sc.i += i + 3
			} else {
				sc.i = len(sc.s)
			}
			continue
		}
		return
	}
}

func (sc *scanner) eof() bool { return sc.i >= len(sc.s) }

func (sc *scanner) peekRune() rune {
	if sc.eof() {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(sc.s[sc.i:])
	return r
}

func (sc *scanner) peekByte(b byte) bool {
	return !sc.eof() && sc.s[sc.i] == b
}

func (sc *scanner) consumeByte(b byte) bool {
	if sc.peekByte(b) {
		sc.i++
		return true
	}
	return false
}

func (sc *scanner) consumeString(s string) bool {
	if strings.HasPrefix(sc.s[sc.i:], s) {
		sc.i += len(s)
		return true
	}
	return false
}

func (sc *scanner) peekIdent(want string) bool {
	start := sc.i
	sc.skipIgnored()
	got := sc.ident()
	sc.i = start
	return got == want
}

func (sc *scanner) ident() string {
	sc.skipIgnored()
	if sc.eof() || !isIdentStart(sc.peekRune()) {
		return ""
	}
	start := sc.i
	_, size := utf8.DecodeRuneInString(sc.s[sc.i:])
	sc.i += size
	for !sc.eof() {
		r, size := utf8.DecodeRuneInString(sc.s[sc.i:])
		if !isIdentCont(r) {
			break
		}
		sc.i += size
	}
	return sc.s[start:sc.i]
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentCont(r rune) bool {
	return isIdentStart(r) || unicode.IsDigit(r)
}
