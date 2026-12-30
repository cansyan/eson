package eson

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"
)

const defaultIndent = "    "

func formatJSONToESON(jsonBytes []byte, opts json.Options) ([]byte, error) {
	multiline := true
	if v, ok := json.GetOption(opts, jsontext.Multiline); ok {
		multiline = v
	}
	indent := defaultIndent
	if v, ok := json.GetOption(opts, jsontext.WithIndent); ok {
		indent = v
	}
	indentPrefix := ""
	if v, ok := json.GetOption(opts, jsontext.WithIndentPrefix); ok {
		indentPrefix = v
	}

	dec := jsontext.NewDecoder(bytes.NewReader(jsonBytes))
	f := &formatter{
		dec:          dec,
		multiline:    multiline,
		indent:       indent,
		indentPrefix: indentPrefix,
		out:          make([]byte, 0, len(jsonBytes)),
	}
	if err := f.writeValue(0); err != nil {
		return nil, err
	}
	return f.out, nil
}

type formatter struct {
	dec          *jsontext.Decoder
	multiline    bool
	indent       string
	indentPrefix string
	out          []byte
}

func (f *formatter) writeValue(depth int) error {
	tok, err := f.dec.ReadToken()
	if err != nil {
		return err
	}
	switch tok.Kind() {
	case '{':
		return f.writeObject(depth)
	case '[':
		return f.writeArray(depth)
	case '"':
		f.writeString(tok.String())
		return nil
	case 'n', 't', 'f', '0':
		f.out = append(f.out, tok.String()...)
		return nil
	default:
		return fmt.Errorf("eson: unexpected JSON token kind %v", tok.Kind())
	}
}

func (f *formatter) writeObject(depth int) error {
	if f.dec.PeekKind() == '}' {
		if _, err := f.dec.ReadToken(); err != nil {
			return err
		}
		f.out = append(f.out, '{', '}')
		return nil
	}

	f.out = append(f.out, '{')
	first := true
	for f.dec.PeekKind() != '}' {
		keyTok, err := f.dec.ReadToken()
		if err != nil {
			return err
		}
		key := keyTok.String()
		if !IsValidIdentifier(key) {
			return fmt.Errorf("eson: invalid object key %q: must match [A-Za-z_][A-Za-z0-9_]*", key)
		}

		if f.multiline {
			f.out = append(f.out, '\n')
			f.writeIndent(depth + 1)
		} else {
			if !first {
				f.out = append(f.out, ',')
			}
			f.out = append(f.out, ' ')
		}
		first = false

		f.out = append(f.out, key...)
		f.out = append(f.out, ':', ' ')
		if err := f.writeValue(depth + 1); err != nil {
			return err
		}
		if f.multiline {
			f.out = append(f.out, ',')
		}
	}

	if _, err := f.dec.ReadToken(); err != nil {
		return err
	}
	if f.multiline {
		f.out = append(f.out, '\n')
		f.writeIndent(depth)
	} else {
		f.out = append(f.out, ' ')
	}
	f.out = append(f.out, '}')
	return nil
}

func (f *formatter) writeArray(depth int) error {
	if f.dec.PeekKind() == ']' {
		if _, err := f.dec.ReadToken(); err != nil {
			return err
		}
		f.out = append(f.out, '[', ']')
		return nil
	}

	f.out = append(f.out, '[')
	first := true
	for f.dec.PeekKind() != ']' {
		if f.multiline {
			f.out = append(f.out, '\n')
			f.writeIndent(depth + 1)
		} else if !first {
			f.out = append(f.out, ',', ' ')
		}
		first = false

		if err := f.writeValue(depth + 1); err != nil {
			return err
		}
		if f.multiline {
			f.out = append(f.out, ',')
		}
	}

	if _, err := f.dec.ReadToken(); err != nil {
		return err
	}
	if f.multiline {
		f.out = append(f.out, '\n')
		f.writeIndent(depth)
	}
	f.out = append(f.out, ']')
	return nil
}

func (f *formatter) writeString(s string) {
	if canUseRawString(s) {
		f.out = append(f.out, '`')
		f.out = append(f.out, s...)
		f.out = append(f.out, '`')
		return
	}
	quoted, _ := jsontext.AppendQuote(f.out, s)
	f.out = quoted
}

func (f *formatter) writeIndent(depth int) {
	f.out = append(f.out, f.indentPrefix...)
	for range depth {
		f.out = append(f.out, f.indent...)
	}
}

// canUseRawString reports whether s is a multiline string that can be safely
// represented as a raw backtick literal without altering its contents.
func canUseRawString(s string) bool {
	if !strings.ContainsRune(s, '\n') {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '`' || c == '\r' || (c < 0x20 && c != '\n' && c != '\t') {
			return false
		}
	}
	return true
}
