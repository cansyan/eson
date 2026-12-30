# eson — Design Principles and Syntax Notes

> **Status:** Experimental design draft  
> **Purpose:** A human-friendly data notation inspired by JSON's data model and Go's syntax and design taste.

## 1. Goals

eson aims to make structured data pleasant to write and maintain without turning it into a programming language.

Its design goals are:

1. **Simplicity** — Keep the grammar small and easy to implement.
2. **Readability** — Reduce visual noise while keeping structure explicit.
3. **Predictability** — Avoid surprising implicit transformations.
4. **Consistency** — Follow Go's established behavior where applicable.
5. **Editability** — Make common edits, especially adding collection elements, convenient.
6. **Compatibility** — Preserve JSON's data model. Interoperability with JSON is important, but the exact conversion rules are intentionally deferred.

A useful summary is:

> JSON's data model, Go-inspired syntax, and a format that's pleasant to write by hand.

## 2. Design philosophy

eson borrows ideas from Go, but it is not intended to become a programming language.

When an unresolved design question has already been addressed by Go, prefer Go's behavior unless there is a compelling reason not to. This is a design preference, not a requirement to copy every Go feature.

Avoid adding language features that are not needed for representing data.

## 3. Objects

### 3.1 Unquoted keys

Object keys must be identifiers. Quoted keys are not allowed.

The proposed identifier syntax is:

```text
[A-Za-z_][A-Za-z0-9_]*
```

Example:

```eson
{
    Name:  "Alice",
    Age:   30,
    email: "alice@example.com",
}
```

Keys containing spaces or punctuation are therefore not supported in the current design.

### 3.2 Unique keys

- Keys within the same object must be unique.
- Duplicate keys are invalid.
- Parsers must reject duplicate keys.
- Implementations must not silently keep the first or last occurrence.

## 4. Arrays

Arrays use square brackets and can contain values of the supported data types.

```eson
[
    "Go",
    "Python",
    "Rust",
]
```

## 5. Trailing commas

Trailing-comma rules are intended to make multiline collections easier to edit.

- In a multiline object, every member must end with a comma.
- In a multiline array, every element must end with a comma.
- In a compact, single-line object or array, the final comma is optional.

Examples:

```eson
{
    Name: "Alice",
    Age:  30,
}
```

```eson
[
    "Go",
    "Python",
    "Rust",
]
```

Compact forms:

```eson
{ Name: "Alice", Age: 30 }
```

```eson
["Go", "Python", "Rust"]
```

The exact parser rule for distinguishing multiline from single-line collections should be specified in the formal grammar. Do not silently assume that formatting and semantic rules are already fully defined.

## 6. Strings

### 6.1 Quoted strings

Double-quoted strings represent regular strings and support escape sequences.

```eson
{
    Message: "Hello,\nAlice!",
}
```

The exact escape-sequence set should be aligned with Go or JSON in a later specification decision.

### 6.2 Raw and multiline strings

Backticks delimit raw strings, following Go's raw string literal design.

```eson
{
    Description: `
Alice is a software engineer.
She enjoys programming in Go and Python.

Currently working on an experimental data format.
`,
}
```

Raw strings may span multiple lines. Their contents are preserved exactly.

Rules:

- Preserve indentation exactly.
- Preserve leading and trailing whitespace inside the delimiters.
- Preserve line breaks.
- Do not interpret escape sequences.
- Do not automatically strip common indentation.
- A backtick cannot appear inside the raw string.

Example:

```eson
{
    SQL: `
        SELECT *
        FROM users
        WHERE age >= 18;
    `,
}
```

The indentation before the SQL statements is part of the string value. It must not be normalized or removed.

## 7. Comments

Support Go-style line comments:

```eson
{
    // Personal information
    Name: "Alice",
    Age:  30,
}
```

The current design includes `//` comments. Block comments (`/* ... */`) are not part of the current design.

## 8. Data model

The intended data model is JSON-like:

- Objects
- Arrays
- Strings
- Numbers
- Booleans (`true`, `false`)
- Null (`null`)

The syntax should remain focused on representing data.

The exact number rules, Unicode handling, duplicate-key behavior, and serialization semantics still need formal specification.

## 9. Features intentionally not included

To keep eson small and predictable, do not introduce these features without an explicit design decision:

- Implicit string values or unquoted string values
- Variable references
- Expressions or evaluation
- Type declarations
- Custom constructors
- Other programming-language features

## 10. Open questions

These topics have not yet been finalized:

- Formal grammar (EBNF)
- Exact rules for deciding whether a collection is multiline
- String escape-sequence details
- Number syntax and numeric limits
- Unicode and character encoding rules
- Whether empty collections have any special formatting rules
- JSON conversion and compatibility rules
- Canonical formatting and formatter behavior

Implementations should not invent incompatible answers to these questions. Keep unresolved behavior isolated until the specification is clarified.

## 11. Current syntax example

The following example combines the currently agreed syntax:

```eson
{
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

    Description: `
        Alice is a software engineer.

        She enjoys building simple and reliable software.
    `,

    Active: true,
    Nickname: null,
}
```

Remember that the indentation inside `Description` is significant and must be preserved exactly.

---

## Guidance for implementers

When implementing eson:

1. Treat this document as a record of agreed design decisions, not a complete formal specification.
2. Do not add syntax or semantics merely because they are convenient to implement.
3. Follow Go's behavior for unresolved questions when appropriate, but document any such choice.
4. Keep parsing, formatting, and JSON interoperability concerns distinct.
5. Prefer a small, readable implementation over unnecessary abstractions.
