// Package flatten turns a JSON document into "key = value" lines.
//
// Object keys are joined with ".". Array elements are addressed with
// bracket-index notation: parent[0], parent[1]. Output is sorted
// lexicographically so that two equivalent inputs produce identical
// output, suitable for use with diff(1).
package flatten

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Flatten reads a single JSON document from r and writes flattened
// "key = value" lines to w.
func Flatten(r io.Reader, w io.Writer) error {
	dec := json.NewDecoder(r)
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
		return x
	case json.Number:
		return x.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}
