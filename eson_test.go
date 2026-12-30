package eson_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	"eson"
)

type Address struct {
	City    string
	Country string
}

type Person struct {
	Name        string
	Age         int
	Email       string `json:"email"`
	Address     Address
	Skills      []string
	Description string
	Active      bool
	Nickname    *string
}

func TestUnmarshalReadmeExample(t *testing.T) {
	const input = `{
    // Basic information
    Name: "Alice",
    Age:  30,
    email: "alice@example.com",

    Address: {
        City:    "Tokyo",
        Country: "Japan",
    },

    Skills: [
        "Go",
        "Python",
    ],

    Description: ` + "`" + `
        Alice is a software engineer.

        She enjoys building simple and reliable software.
    ` + "`" + `,

    Active: true,
    Nickname: null,
}`

	var got Person
	if err := eson.Unmarshal([]byte(input), &got); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if got.Name != "Alice" || got.Age != 30 || got.Email != "alice@example.com" {
		t.Fatalf("unexpected basic fields: %+v", got)
	}
	if got.Address != (Address{City: "Tokyo", Country: "Japan"}) {
		t.Fatalf("unexpected address: %+v", got.Address)
	}
	if len(got.Skills) != 2 || got.Skills[0] != "Go" || got.Skills[1] != "Python" {
		t.Fatalf("unexpected skills: %+v", got.Skills)
	}
	wantDesc := "\n        Alice is a software engineer.\n\n        She enjoys building simple and reliable software.\n    "
	if got.Description != wantDesc {
		t.Fatalf("description mismatch:\ngot:  %q\nwant: %q", got.Description, wantDesc)
	}
	if !got.Active || got.Nickname != nil {
		t.Fatalf("unexpected active/nickname: %v, %v", got.Active, got.Nickname)
	}
}

func TestMarshalAndRoundTrip(t *testing.T) {
	p := Person{
		Name:    "Alice",
		Age:     30,
		Email:   "alice@example.com",
		Address: Address{City: "Tokyo", Country: "Japan"},
		Skills:  []string{"Go", "Python"},
		Description: "\n        Alice is a software engineer.\n    ",
		Active:   true,
		Nickname: nil,
	}

	data, err := eson.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	text := string(data)
	if !strings.Contains(text, "Name: \"Alice\",") {
		t.Fatalf("expected unquoted key and trailing comma in:\n%s", text)
	}
	if !strings.Contains(text, "email: \"alice@example.com\",") {
		t.Fatalf("expected json tag name 'email' in:\n%s", text)
	}
	if !strings.Contains(text, "Description: `\n        Alice is a software engineer.\n    `,") {
		t.Fatalf("expected raw multiline string in:\n%s", text)
	}

	var roundTrip Person
	if err := eson.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("round-trip Unmarshal failed: %v\ndata:\n%s", err, text)
	}
	if roundTrip.Name != p.Name || roundTrip.Age != p.Age || roundTrip.Email != p.Email ||
		roundTrip.Address != p.Address || roundTrip.Description != p.Description ||
		roundTrip.Active != p.Active || len(roundTrip.Skills) != len(p.Skills) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", roundTrip, p)
	}
}

func TestCompactFormatting(t *testing.T) {
	type pair struct {
		Name string
		Age  int
	}
	data, err := eson.Marshal(pair{Name: "Alice", Age: 30}, jsontext.Multiline(false))
	if err != nil {
		t.Fatalf("Marshal compact failed: %v", err)
	}
	want := `{ Name: "Alice", Age: 30 }`
	if string(data) != want {
		t.Fatalf("got %q, want %q", string(data), want)
	}

	var got pair
	if err := eson.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal compact failed: %v", err)
	}
	if got.Name != "Alice" || got.Age != 30 {
		t.Fatalf("unexpected compact unmarshal: %+v", got)
	}
}

func TestTrailingCommaRules(t *testing.T) {
	valid := []string{
		`{}`,
		`[]`,
		`{ Name: "Alice", Age: 30 }`,
		`{ Name: "Alice", Age: 30, }`,
		`["Go", "Python", "Rust"]`,
		`["Go", "Python", "Rust",]`,
		"{\n    Name: \"Alice\",\n}",
		"[\n    \"Go\",\n]",
	}
	for _, src := range valid {
		var v any
		if err := eson.Unmarshal([]byte(src), &v); err != nil {
			t.Errorf("expected valid eson %q, got error: %v", src, err)
		}
	}

	invalid := []string{
		"{\n    Name: \"Alice\"\n}",
		"{\n    Name: \"Alice\",\n    Age: 30\n}",
		"[\n    \"Go\"\n]",
		"[\n    \"Go\",\n    \"Python\"\n]",
		`{ Name: "Alice" Age: 30 }`,
		`["Go" "Python"]`,
		`{ Name: "Alice",, }`,
		`["Go",,]`,
	}
	for _, src := range invalid {
		var v any
		if err := eson.Unmarshal([]byte(src), &v); err == nil {
			t.Errorf("expected error for invalid eson %q, got nil", src)
		}
	}
}

func TestKeysAndDuplicateRejection(t *testing.T) {
	invalid := []string{
		`{ "Name": "Alice" }`,
		"{ `Name`: \"Alice\" }",
		`{ 123: "Alice" }`,
		`{ Name: "Alice", Name: "Bob" }`,
		"{\n    A: {\n        X: 1,\n        X: 2,\n    },\n}",
	}
	for _, src := range invalid {
		var v any
		if err := eson.Unmarshal([]byte(src), &v); err == nil {
			t.Errorf("expected error for %q, got nil", src)
		}
	}

	// Marshal must also reject non-identifier map keys.
	badMap := map[string]int{"not valid": 1}
	if _, err := eson.Marshal(badMap); err == nil {
		t.Fatal("expected Marshal to reject non-identifier map key, got nil")
	}
}

func TestStringsAndComments(t *testing.T) {
	// Raw strings preserve backslashes and whitespace literally.
	rawInput := "{\n    Path: `C:\\Users\\alice\\`,\n    SQL: `\n        SELECT 1;\n    `,\n}"
	var m map[string]string
	if err := eson.Unmarshal([]byte(rawInput), &m); err != nil {
		t.Fatalf("Unmarshal raw strings failed: %v", err)
	}
	if m["Path"] != `C:\Users\alice\` {
		t.Fatalf("unexpected raw Path: %q", m["Path"])
	}
	if m["SQL"] != "\n        SELECT 1;\n    " {
		t.Fatalf("unexpected raw SQL: %q", m["SQL"])
	}

	// Quoted string escapes including surrogate pair.
	escapedInput := `{ Msg: "Hello,\n\t\"World\"\u0021 \uD83D\uDE00" }`
	if err := eson.Unmarshal([]byte(escapedInput), &m); err != nil {
		t.Fatalf("Unmarshal escaped string failed: %v", err)
	}
	if m["Msg"] != "Hello,\n\t\"World\"! 😀" {
		t.Fatalf("unexpected Msg: %q", m["Msg"])
	}

	// Block comments and unquoted string values must be rejected.
	for _, bad := range []string{
		`/* comment */ { A: 1 }`,
		`{ A: unquoted }`,
		`{ A: nil }`,
		`{ A: ` + "`unterminated" + ` }`,
		"{ A: \"line1\nline2\" }",
	} {
		var v any
		if err := eson.Unmarshal([]byte(bad), &v); err == nil {
			t.Errorf("expected error for %q, got nil", bad)
		}
	}
}

func TestJSONV2OptionsIntegration(t *testing.T) {
	type Item struct {
		ID   int    `json:"id"`
		Name string `json:"name,omitzero"`
	}

	// OmitZeroStructFields / omitzero tag
	data, err := eson.Marshal(Item{ID: 42})
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	if strings.Contains(string(data), "name:") {
		t.Fatalf("expected omitzero field 'name' to be omitted:\n%s", data)
	}

	// RejectUnknownMembers
	var item Item
	err = eson.Unmarshal([]byte(`{ id: 1, extra: "nope" }`), &item, json.RejectUnknownMembers(true))
	if !errors.Is(err, json.ErrUnknownName) {
		t.Fatalf("expected json.ErrUnknownName, got: %v", err)
	}

	// MatchCaseInsensitiveNames
	err = eson.Unmarshal([]byte(`{ ID: 7, NAME: "ok" }`), &item, json.MatchCaseInsensitiveNames(true))
	if err != nil {
		t.Fatalf("MatchCaseInsensitiveNames failed: %v", err)
	}
	if item.ID != 7 || item.Name != "ok" {
		t.Fatalf("unexpected item: %+v", item)
	}

	// Deterministic map ordering
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	det, err := eson.Marshal(m, json.Deterministic(true), jsontext.Multiline(false))
	if err != nil {
		t.Fatalf("Deterministic Marshal failed: %v", err)
	}
	if string(det) != `{ a: 1, b: 2, c: 3 }` {
		t.Fatalf("unexpected deterministic output: %s", det)
	}
}
