package audit

import (
	"fmt"
	"strings"
)

// Specificity represents CSS selector specificity (id, class/attr/pseudo-class, type/pseudo-element).
type Specificity struct {
	ID    int `json:"id"`
	Class int `json:"class"`
	Type  int `json:"type"`
}

func (s Specificity) String() string {
	return fmt.Sprintf("(%d,%d,%d)", s.ID, s.Class, s.Type)
}

// Compare returns -1 if s < other, 0 if equal, 1 if s > other.
func (s Specificity) Compare(other Specificity) int {
	if s.ID != other.ID {
		if s.ID < other.ID {
			return -1
		}
		return 1
	}
	if s.Class != other.Class {
		if s.Class < other.Class {
			return -1
		}
		return 1
	}
	if s.Type != other.Type {
		if s.Type < other.Type {
			return -1
		}
		return 1
	}
	return 0
}

func (s Specificity) add(other Specificity) Specificity {
	return Specificity{
		ID:    s.ID + other.ID,
		Class: s.Class + other.Class,
		Type:  s.Type + other.Type,
	}
}

// SelectorSpecificity returns the highest specificity across a comma-separated CSS selector list.
func SelectorSpecificity(selector string) Specificity {
	best := Specificity{}
	for _, item := range splitSelectorList(selector) {
		spec := complexSelectorSpecificity(item)
		if spec.Compare(best) > 0 {
			best = spec
		}
	}
	return best
}

func splitSelectorList(selector string) []string {
	var parts []string
	start := 0
	parenDepth, bracketDepth := 0, 0
	var quote byte
	for i := 0; i < len(selector); i++ {
		ch := selector[i]
		if quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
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
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		case ',':
			if parenDepth == 0 && bracketDepth == 0 {
				if part := strings.TrimSpace(selector[start:i]); part != "" {
					parts = append(parts, part)
				}
				start = i + 1
			}
		}
	}
	if part := strings.TrimSpace(selector[start:]); part != "" {
		parts = append(parts, part)
	}
	return parts
}

func complexSelectorSpecificity(sel string) Specificity {
	var spec Specificity
	i := 0
	for i < len(sel) {
		ch := sel[i]
		if isCSSSpace(ch) || ch == '>' || ch == '+' || ch == '~' || ch == '|' || ch == '*' {
			i++
			continue
		}
		switch ch {
		case '#':
			i++
			i = scanIdent(sel, i)
			spec.ID++
		case '.':
			i++
			i = scanIdent(sel, i)
			spec.Class++
		case '[':
			i = skipBracket(sel, i)
			spec.Class++
		case ':':
			if i+1 < len(sel) && sel[i+1] == ':' {
				i += 2
				i = scanIdent(sel, i)
				if i < len(sel) && sel[i] == '(' {
					_, next := readBalancedParen(sel, i)
					i = next
				}
				spec.Type++
				continue
			}
			i++
			nameStart := i
			i = scanIdent(sel, i)
			name := strings.ToLower(sel[nameStart:i])
			if i < len(sel) && sel[i] == '(' {
				inner, next := readBalancedParen(sel, i)
				i = next
				switch name {
				case "where":
					// :where() contributes zero specificity.
				case "is", "not", "has", "-webkit-any", "-moz-any":
					spec = spec.add(SelectorSpecificity(inner))
				case "nth-child", "nth-last-child":
					spec.Class++
					if idx := findTopLevelOf(inner); idx >= 0 {
						spec = spec.add(SelectorSpecificity(inner[idx:]))
					}
				default:
					spec.Class++
				}
			} else if name != "" {
				spec.Class++
			}
		default:
			if isIdentStart(ch) {
				i = scanIdent(sel, i)
				// Namespace prefix foo|bar shouldn't count twice.
				if i < len(sel) && sel[i] == '|' {
					i++
					if i < len(sel) && sel[i] == '*' {
						i++
						continue
					}
					if i < len(sel) && isIdentStart(sel[i]) {
						i = scanIdent(sel, i)
					}
				}
				spec.Type++
			} else {
				i++
			}
		}
	}
	return spec
}

func isCSSSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b == '-' || b == '\\' || b >= 0x80
}

func isIdentChar(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}

func scanIdent(s string, i int) int {
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			i += 2
			continue
		}
		if !isIdentChar(s[i]) {
			break
		}
		i++
	}
	return i
}

func skipBracket(s string, i int) int {
	i++ // skip '['
	var quote byte
	for i < len(s) {
		ch := s[i]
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
		if ch == '\'' || ch == '"' {
			quote = ch
		} else if ch == ']' {
			return i + 1
		}
		i++
	}
	return len(s)
}

func readBalancedParen(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '(' {
		return "", i
	}
	start := i + 1
	depth := 1
	i++
	var quote byte
	for i < len(s) && depth > 0 {
		ch := s[i]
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
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start:i], i + 1
			}
		}
		i++
	}
	return s[start:], len(s)
}

func findTopLevelOf(s string) int {
	parenDepth, bracketDepth := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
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
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		default:
			if parenDepth == 0 && bracketDepth == 0 && i+4 <= len(s) {
				if isCSSSpace(s[i]) && strings.EqualFold(s[i+1:i+3], "of") && isCSSSpace(s[i+3]) {
					return i + 4
				}
			}
		}
	}
	return -1
}
