package eson

import (
	"encoding/json/jsontext"
	"fmt"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// parseESONToJSON validates eson syntax and translates it into a valid JSON
// byte slice suitable for encoding/json/v2.Unmarshal.
func parseESONToJSON(src []byte) ([]byte, error) {
	if !utf8.Valid(src) {
		return nil, &SyntaxError{Message: "input is not valid UTF-8"}
	}
	p := &parser{
		src: src,
		out: make([]byte, 0, len(src)),
	}
	if _, err := p.skipTrivia(); err != nil {
		return nil, err
	}
	if p.pos >= len(p.src) {
		return nil, p.errAt(p.pos, "unexpected end of input")
	}
	if err := p.parseValue(); err != nil {
		return nil, err
	}
	if _, err := p.skipTrivia(); err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		return nil, p.errAt(p.pos, fmt.Sprintf("unexpected trailing character %q", p.src[p.pos]))
	}
	return p.out, nil
}

type parser struct {
	src []byte
	pos int
	out []byte
}

func (p *parser) errAt(offset int, msg string) *SyntaxError {
	if offset > len(p.src) {
		offset = len(p.src)
	}
	line, col := 1, 1
	for i := 0; i < offset; i++ {
		if p.src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return &SyntaxError{
		Offset:  offset,
		Line:    line,
		Column:  col,
		Message: msg,
	}
}

// skipTrivia advances past whitespace and // line comments, reporting whether
// any newline was encountered in the skipped trivia.
func (p *parser) skipTrivia() (sawNewline bool, err error) {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch c {
		case ' ', '\t', '\r':
			p.pos++
		case '\n':
			sawNewline = true
			p.pos++
		case '/':
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '/' {
				p.pos += 2
				for p.pos < len(p.src) && p.src[p.pos] != '\n' {
					p.pos++
				}
				continue
			}
			return sawNewline, nil
		default:
			return sawNewline, nil
		}
	}
	return sawNewline, nil
}

func (p *parser) parseValue() error {
	if p.pos >= len(p.src) {
		return p.errAt(p.pos, "expected value, got EOF")
	}
	switch c := p.src[p.pos]; c {
	case '{':
		return p.parseObject()
	case '[':
		return p.parseArray()
	case '"':
		return p.parseQuotedString()
	case '`':
		return p.parseRawString()
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.parseNumber()
	case 't', 'f', 'n':
		return p.parseLiteral()
	default:
		return p.errAt(p.pos, fmt.Sprintf("unexpected character %q", c))
	}
}

func (p *parser) parseObject() error {
	openPos := p.pos
	p.pos++ // consume '{'
	p.out = append(p.out, '{')

	multiline, err := p.skipTrivia()
	if err != nil {
		return err
	}
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		p.out = append(p.out, '}')
		return nil
	}

	seen := make(map[string]struct{})
	count := 0
	for {
		if p.pos >= len(p.src) {
			return p.errAt(openPos, "unterminated object")
		}
		if p.src[p.pos] == '"' || p.src[p.pos] == '`' {
			return p.errAt(p.pos, "quoted object keys are not allowed")
		}
		if !isIdentStart(p.src[p.pos]) {
			return p.errAt(p.pos, fmt.Sprintf("expected object key identifier, got %q", p.src[p.pos]))
		}
		keyStart := p.pos
		p.pos++
		for p.pos < len(p.src) && isIdentContinue(p.src[p.pos]) {
			p.pos++
		}
		key := string(p.src[keyStart:p.pos])
		if _, dup := seen[key]; dup {
			return p.errAt(keyStart, fmt.Sprintf("duplicate object key %q", key))
		}
		seen[key] = struct{}{}

		if count > 0 {
			p.out = append(p.out, ',')
		}
		count++
		p.out = append(p.out, '"')
		p.out = append(p.out, key...)
		p.out = append(p.out, '"', ':')

		nl, err := p.skipTrivia()
		if err != nil {
			return err
		}
		if nl {
			multiline = true
		}
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return p.errAt(p.pos, "expected ':' after object key")
		}
		p.pos++ // consume ':'

		nl, err = p.skipTrivia()
		if err != nil {
			return err
		}
		if nl {
			multiline = true
		}
		if err := p.parseValue(); err != nil {
			return err
		}

		nl, err = p.skipTrivia()
		if err != nil {
			return err
		}
		if nl {
			multiline = true
		}
		if p.pos >= len(p.src) {
			return p.errAt(openPos, "unterminated object")
		}

		switch p.src[p.pos] {
		case ',':
			p.pos++
			nl, err = p.skipTrivia()
			if err != nil {
				return err
			}
			if nl {
				multiline = true
			}
			if p.pos < len(p.src) && p.src[p.pos] == '}' {
				p.pos++
				p.out = append(p.out, '}')
				return nil
			}
		case '}':
			if multiline {
				return p.errAt(p.pos, "multiline object requires a trailing comma")
			}
			p.pos++
			p.out = append(p.out, '}')
			return nil
		default:
			return p.errAt(p.pos, fmt.Sprintf("expected ',' or '}' in object, got %q", p.src[p.pos]))
		}
	}
}

func (p *parser) parseArray() error {
	openPos := p.pos
	p.pos++ // consume '['
	p.out = append(p.out, '[')

	multiline, err := p.skipTrivia()
	if err != nil {
		return err
	}
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		p.out = append(p.out, ']')
		return nil
	}

	count := 0
	for {
		if p.pos >= len(p.src) {
			return p.errAt(openPos, "unterminated array")
		}
		if count > 0 {
			p.out = append(p.out, ',')
		}
		count++
		if err := p.parseValue(); err != nil {
			return err
		}

		nl, err := p.skipTrivia()
		if err != nil {
			return err
		}
		if nl {
			multiline = true
		}
		if p.pos >= len(p.src) {
			return p.errAt(openPos, "unterminated array")
		}

		switch p.src[p.pos] {
		case ',':
			p.pos++
			nl, err = p.skipTrivia()
			if err != nil {
				return err
			}
			if nl {
				multiline = true
			}
			if p.pos < len(p.src) && p.src[p.pos] == ']' {
				p.pos++
				p.out = append(p.out, ']')
				return nil
			}
		case ']':
			if multiline {
				return p.errAt(p.pos, "multiline array requires a trailing comma")
			}
			p.pos++
			p.out = append(p.out, ']')
			return nil
		default:
			return p.errAt(p.pos, fmt.Sprintf("expected ',' or ']' in array, got %q", p.src[p.pos]))
		}
	}
}

func (p *parser) parseQuotedString() error {
	start := p.pos
	p.pos++ // consume opening '"'
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '"' {
			p.pos++
			p.out = append(p.out, p.src[start:p.pos]...)
			return nil
		}
		if c < 0x20 {
			return p.errAt(p.pos, "unescaped control character in string")
		}
		if c == '\\' {
			p.pos++
			if p.pos >= len(p.src) {
				return p.errAt(start, "unterminated string")
			}
			esc := p.src[p.pos]
			switch esc {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				p.pos++
			case 'u':
				if err := p.consumeUnicodeEscape(); err != nil {
					return err
				}
			default:
				return p.errAt(p.pos, fmt.Sprintf("invalid escape sequence \\%c", esc))
			}
			continue
		}
		p.pos++
	}
	return p.errAt(start, "unterminated string")
}

func (p *parser) consumeUnicodeEscape() error {
	// p.pos points at 'u'
	if p.pos+4 >= len(p.src) {
		return p.errAt(p.pos, "incomplete \\uXXXX escape")
	}
	r1, err := strconv.ParseUint(string(p.src[p.pos+1:p.pos+5]), 16, 16)
	if err != nil {
		return p.errAt(p.pos, "invalid \\uXXXX escape")
	}
	p.pos += 5
	if utf16.IsSurrogate(rune(r1)) && p.pos+5 < len(p.src) && p.src[p.pos] == '\\' && p.src[p.pos+1] == 'u' {
		r2, err := strconv.ParseUint(string(p.src[p.pos+2:p.pos+6]), 16, 16)
		if err == nil && utf16.IsSurrogate(rune(r2)) {
			p.pos += 6
		}
	}
	return nil
}

func (p *parser) parseRawString() error {
	start := p.pos
	p.pos++ // consume opening '`'
	contentStart := p.pos
	for p.pos < len(p.src) {
		if p.src[p.pos] == '`' {
			raw := p.src[contentStart:p.pos]
			p.pos++ // consume closing '`'
			quoted, err := jsontext.AppendQuote(p.out, raw)
			if err != nil {
				return p.errAt(start, err.Error())
			}
			p.out = quoted
			return nil
		}
		p.pos++
	}
	return p.errAt(start, "unterminated raw string")
}

func (p *parser) parseNumber() error {
	start := p.pos
	if p.src[p.pos] == '-' {
		p.pos++
	}
	if p.pos >= len(p.src) {
		return p.errAt(start, "invalid number")
	}
	if p.src[p.pos] == '0' {
		p.pos++
	} else if p.src[p.pos] >= '1' && p.src[p.pos] <= '9' {
		p.pos++
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	} else {
		return p.errAt(start, "invalid number")
	}

	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return p.errAt(p.pos, "invalid fractional number")
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}

	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if p.pos >= len(p.src) || p.src[p.pos] < '0' || p.src[p.pos] > '9' {
			return p.errAt(p.pos, "invalid exponent in number")
		}
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	}

	p.out = append(p.out, p.src[start:p.pos]...)
	return nil
}

func (p *parser) parseLiteral() error {
	start := p.pos
	for p.pos < len(p.src) && isIdentContinue(p.src[p.pos]) {
		p.pos++
	}
	lit := string(p.src[start:p.pos])
	switch lit {
	case "true", "false", "null":
		p.out = append(p.out, lit...)
		return nil
	default:
		return p.errAt(start, fmt.Sprintf("unexpected identifier %q (only true, false, null are valid literals)", lit))
	}
}
