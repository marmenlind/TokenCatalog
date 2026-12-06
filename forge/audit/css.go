package audit

import (
	"regexp"
	"strings"
)

type cssDecl struct {
	File     string
	Line     int
	AtRule   string
	Selector string
	Property string
	Value    string
}

var commentRE = regexp.MustCompile(`(?s)/\*.*?\*/`)

// scanCSSDeclarations extracts declarations from CSS while preserving line numbers
// and enclosing at-rule context (@media, @supports, @container, @starting-style, etc.).
func scanCSSDeclarations(file, css string) []cssDecl {
	cleaned := commentRE.ReplaceAllStringFunc(css, func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == '\n' {
				return r
			}
			return ' '
		}, s)
	})
	var out []cssDecl
	parseCSSBlock(file, cleaned, 0, len(cleaned), "", &out)
	return out
}

func parseCSSBlock(file, css string, start, end int, atRule string, out *[]cssDecl) {
	i := start
	for i < end {
		// Skip whitespace and stray semicolons.
		for i < end && (isCSSSpace(css[i]) || css[i] == ';') {
			i++
		}
		if i >= end {
			break
		}

		preludeStart := i
		parenDepth := 0
		var quote byte
		foundBrace := false
		for i < end {
			ch := css[i]
			if quote != 0 {
				if ch == '\\' {
					i += 2
					continue
				}
				if ch == quote {
					quote = 0
				}
				i++
				continue
			}
			switch ch {
			case '\'', '"':
				quote = ch
			case '(':
				parenDepth++
			case ')':
				if parenDepth > 0 {
					parenDepth--
				}
			case ';':
				if parenDepth == 0 {
					i++
					goto nextStmt
				}
			case '{':
				if parenDepth == 0 {
					foundBrace = true
					goto handleBlock
				}
			}
			i++
		}

	nextStmt:
		if !foundBrace {
			continue
		}

	handleBlock:
		prelude := normalizeSpaces(css[preludeStart:i])
		bodyStart := i + 1
		bodyEnd := findMatchingBrace(css, i, end)
		if bodyEnd < 0 {
			break
		}

		if strings.HasPrefix(prelude, "@") {
			lower := strings.ToLower(prelude)
			if isRuleContainerAtRule(lower) {
				nestedAt := prelude
				if atRule != "" {
					nestedAt = atRule + " / " + prelude
				}
				parseCSSBlock(file, css, bodyStart, bodyEnd, nestedAt, out)
			}
			// Skip @font-face, @keyframes, @property, @page declaration/keyframe bodies.
		} else if prelude != "" {
			extractDeclarations(file, css, bodyStart, bodyEnd, atRule, prelude, out)
		}
		i = bodyEnd + 1
	}
}

func isRuleContainerAtRule(lowerPrelude string) bool {
	for _, prefix := range []string{"@media", "@supports", "@container", "@starting-style", "@layer", "@scope", "@document"} {
		if strings.HasPrefix(lowerPrelude, prefix) {
			return true
		}
	}
	return false
}

func findMatchingBrace(css string, openIdx, end int) int {
	depth := 1
	i := openIdx + 1
	var quote byte
	for i < end {
		ch := css[i]
		if quote != 0 {
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == quote {
				quote = 0
			}
			i++
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return end
}

func extractDeclarations(file, css string, bodyStart, bodyEnd int, atRule, selector string, out *[]cssDecl) {
	declStart := bodyStart
	parenDepth := 0
	var quote byte
	for i := bodyStart; i <= bodyEnd; i++ {
		var ch byte
		if i < bodyEnd {
			ch = css[i]
		} else {
			ch = ';'
		}
		if i < bodyEnd && quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if i < bodyEnd {
			switch ch {
			case '\'', '"':
				quote = ch
				continue
			case '(':
				parenDepth++
				continue
			case ')':
				if parenDepth > 0 {
					parenDepth--
				}
				continue
			}
		}
		if ch != ';' || parenDepth != 0 {
			continue
		}
		rawDecl := css[declStart:i]
		trimmed := strings.TrimSpace(rawDecl)
		if prop, val, ok := strings.Cut(trimmed, ":"); ok {
			leadTrimmed := strings.TrimLeft(rawDecl, " \t\r\n\f")
			offset := declStart + (len(rawDecl) - len(leadTrimmed))
			line := strings.Count(css[:offset], "\n") + 1
			*out = append(*out, cssDecl{
				File:     file,
				Line:     line,
				AtRule:   atRule,
				Selector: selector,
				Property: strings.TrimSpace(prop),
				Value:    strings.TrimSpace(val),
			})
		}
		declStart = i + 1
	}
}

func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
