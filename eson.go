// Package eson implements experimental serialization and deserialization for
// eson, a human-friendly data notation inspired by JSON's data model and Go's
// syntax.
//
// Semantic mapping between Go values and eson data is delegated to the standard
// library's [encoding/json/v2] package, so [Marshal] and [Unmarshal] accept
// [json.Options] and respect `json` struct tags, [json.Marshaler],
// [json.Unmarshaler], [json.MarshalerTo], [json.UnmarshalerFrom], and options
// such as [json.Deterministic], [json.RejectUnknownMembers], and
// [jsontext.Multiline].
//
// # Unresolved Design Choices
//
// The eson design draft leaves several areas open for formal specification.
// This implementation adopts the following Go/JSON-aligned choices:
//   - Multiline detection: a non-empty object or array is multiline if any
//     whitespace or comment between its opening and closing delimiters contains
//     a newline ('\n'). Multiline collections require a trailing comma on the
//     final member or element; single-line collections make it optional.
//   - Quoted strings: follow JSON (RFC 8259) escape sequences (\", \\, \/, \b,
//     \f, \n, \r, \t, \uXXXX) and require valid UTF-8.
//   - Numbers: follow JSON (RFC 8259) number syntax.
//   - Default formatting: Marshal emits multiline output with 4-space
//     indentation unless configured otherwise via [jsontext.Multiline] or
//     [jsontext.WithIndent].
package eson

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

// SyntaxError represents a syntactic error encountered while parsing or
// formatting eson data.
type SyntaxError struct {
	Offset  int
	Line    int
	Column  int
	Message string
}

func (e *SyntaxError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("eson: syntax error at line %d, column %d (offset %d): %s", e.Line, e.Column, e.Offset, e.Message)
	}
	return fmt.Sprintf("eson: syntax error at offset %d: %s", e.Offset, e.Message)
}

// Marshal serializes a Go value into eson format according to the provided
// [json.Options] and [jsontext.Options].
//
// Object keys (from struct field names, `json` tags, or map keys) must be valid
// eson identifiers matching [A-Za-z_][A-Za-z0-9_]*. Marshal returns an error
// if any object key is not a valid identifier.
func Marshal(in any, opts ...json.Options) (out []byte, err error) {
	joined := json.JoinOptions(opts...)
	// Marshal to compact JSON first so encoding/json/v2 handles all Go types,
	// struct tags, custom marshalers, and semantic options.
	jsonBytes, err := json.Marshal(in, joined, jsontext.Multiline(false))
	if err != nil {
		return nil, err
	}
	return formatJSONToESON(jsonBytes, joined)
}

// Unmarshal parses eson-encoded data and stores the result in the value pointed
// to by out, following [encoding/json/v2] semantics and options.
func Unmarshal(in []byte, out any, opts ...json.Options) (err error) {
	jsonBytes, err := parseESONToJSON(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonBytes, out, opts...)
}

// IsValidIdentifier reports whether s is a valid eson object key matching
// [A-Za-z_][A-Za-z0-9_]*.
func IsValidIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i == 0 {
			if !isIdentStart(c) {
				return false
			}
		} else if !isIdentContinue(c) {
			return false
		}
	}
	return true
}

func isIdentStart(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
}

func isIdentContinue(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}
