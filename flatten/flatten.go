// Package flatten turns a JSON (or JSONC) document into "key = value" lines.
//
// Object keys are joined with ".". Array elements are addressed with
// bracket-index notation: parent[0], parent[1]. String values are
// double-quoted (via strconv.Quote) so they are unambiguous next to
// numeric/boolean values and so embedded newlines do not break the
// line-oriented format. Output is sorted lexicographically so that two
// equivalent inputs produce identical output, suitable for diff(1).
//
// JSONC quirks accepted on input: // line comments, /* */ block
// comments, and trailing commas inside objects/arrays. Plain JSON is
// unaffected by the preprocessor.
package flatten

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Flatten reads a single JSON or JSONC document from r and writes
// flattened "key = value" lines to w.
func Flatten(r io.Reader, w io.Writer) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}
	src = stripJSONC(src)

	dec := json.NewDecoder(bytes.NewReader(src))
	dec.UseNumber()
	var v interface{}
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf("decoding json: %w", err)
	}

	pairs := walk(nil, v)
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].key < pairs[j].key })
	for _, p := range pairs {
		var err error
		if p.key == "" {
			_, err = fmt.Fprintln(w, p.value)
		} else {
			_, err = fmt.Fprintf(w, "%s = %s\n", p.key, p.value)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

type pair struct {
	key   string
	value string
}

func walk(prefix []string, v interface{}) []pair {
	switch x := v.(type) {
	case map[string]interface{}:
		if len(x) == 0 {
			return []pair{{key: joinKey(prefix), value: "{}"}}
		}
		var out []pair
		for k, val := range x {
			next := append(copyKeys(prefix), k)
			out = append(out, walk(next, val)...)
		}
		return out
	case []interface{}:
		if len(x) == 0 {
			return []pair{{key: joinKey(prefix), value: "[]"}}
		}
		var out []pair
		for i, val := range x {
			next := copyKeys(prefix)
			idx := "[" + strconv.Itoa(i) + "]"
			if len(next) == 0 {
				next = []string{idx}
			} else {
				next[len(next)-1] += idx
			}
			out = append(out, walk(next, val)...)
		}
		return out
	default:
		return []pair{{key: joinKey(prefix), value: formatScalar(v)}}
	}
}

func copyKeys(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	return out
}

func joinKey(parts []string) string {
	return strings.Join(parts, ".")
}

func formatScalar(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case string:
		// Quote so "8080" and 8080 are distinguishable in the output,
		// and so embedded newlines/tabs don't break the line format.
		return strconv.Quote(x)
	case json.Number:
		return x.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

// stripJSONC removes // line comments, /* */ block comments, and
// trailing commas in objects/arrays. Comments and commas inside JSON
// string literals are left intact. Plain JSON without comments or
// trailing commas is returned unchanged.
func stripJSONC(src []byte) []byte {
	// Pass 1: strip comments.
	noComments := make([]byte, 0, len(src))
	for i, n := 0, len(src); i < n; {
		c := src[i]
		switch {
		case c == '"':
			// Copy string literal verbatim, honoring escape sequences.
			noComments = append(noComments, c)
			i++
			for i < n {
				ch := src[i]
				noComments = append(noComments, ch)
				i++
				if ch == '\\' && i < n {
					noComments = append(noComments, src[i])
					i++
					continue
				}
				if ch == '"' {
					break
				}
			}
		case c == '/' && i+1 < n && src[i+1] == '/':
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && src[i+1] == '*':
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				// Unterminated block comment; let the JSON decoder
				// surface a useful error by leaving remaining bytes.
				i = n
			}
		default:
			noComments = append(noComments, c)
			i++
		}
	}

	// Pass 2: drop trailing commas. With comments already gone, the
	// lookahead only has to skip whitespace.
	out := make([]byte, 0, len(noComments))
	for i, n := 0, len(noComments); i < n; {
		c := noComments[i]
		if c == '"' {
			out = append(out, c)
			i++
			for i < n {
				ch := noComments[i]
				out = append(out, ch)
				i++
				if ch == '\\' && i < n {
					out = append(out, noComments[i])
					i++
					continue
				}
				if ch == '"' {
					break
				}
			}
			continue
		}
		if c == ',' {
			j := i + 1
			for j < n && isJSONSpace(noComments[j]) {
				j++
			}
			if j < n && (noComments[j] == '}' || noComments[j] == ']') {
				i++
				continue
			}
		}
		out = append(out, c)
		i++
	}
	return out
}

func isJSONSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}
