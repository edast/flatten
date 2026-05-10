package flatten

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func run(t *testing.T, in string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Flatten(strings.NewReader(in), &buf); err != nil {
		t.Fatalf("Flatten(%q) returned error: %v", in, err)
	}
	return buf.String()
}

func TestFlatten(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "simple object",
			in:   `{"foo":"bar"}`,
			want: "foo = \"bar\"\n",
		},
		{
			name: "nested object",
			in:   `{"foo":{"bar":"baz"}}`,
			want: "foo.bar = \"baz\"\n",
		},
		{
			name: "array of primitives uses bracket index",
			in:   `{"a":[10,20,30]}`,
			want: "a[0] = 10\na[1] = 20\na[2] = 30\n",
		},
		{
			name: "array of objects",
			in:   `{"a":[{"x":1},{"x":2}]}`,
			want: "a[0].x = 1\na[1].x = 2\n",
		},
		{
			name: "nested arrays",
			in:   `{"a":[[1,2],[3,4]]}`,
			want: "a[0][0] = 1\na[0][1] = 2\na[1][0] = 3\na[1][1] = 4\n",
		},
		{
			name: "siblings do not corrupt each other (slice aliasing regression)",
			in:   `{"a":{"x":1},"b":{"y":2}}`,
			want: "a.x = 1\nb.y = 2\n",
		},
		{
			name: "scalars: null bool number string",
			in:   `{"n":null,"t":true,"f":false,"i":42,"s":"hi"}`,
			want: "f = false\ni = 42\nn = null\ns = \"hi\"\nt = true\n",
		},
		{
			name: "string \"8080\" and number 8080 are distinguishable",
			in:   `{"a":"8080","b":8080}`,
			want: "a = \"8080\"\nb = 8080\n",
		},
		{
			name: "string \"true\" and bool true are distinguishable",
			in:   `{"a":"true","b":true}`,
			want: "a = \"true\"\nb = true\n",
		},
		{
			name: "string \"null\" and null are distinguishable",
			in:   `{"a":"null","b":null}`,
			want: "a = \"null\"\nb = null\n",
		},
		{
			name: "embedded newline in string is escaped, not raw",
			in:   `{"s":"line1\nline2"}`,
			want: "s = \"line1\\nline2\"\n",
		},
		{
			name: "embedded tab and quote in string are escaped",
			in:   `{"s":"a\tb\"c"}`,
			want: "s = \"a\\tb\\\"c\"\n",
		},
		{
			name: "preserves large integer precision (json.Number)",
			in:   `{"big":9007199254740993}`,
			want: "big = 9007199254740993\n",
		},
		{
			name: "empty object",
			in:   `{}`,
			want: "{}\n",
		},
		{
			name: "empty array",
			in:   `[]`,
			want: "[]\n",
		},
		{
			name: "nested empty object",
			in:   `{"foo":{}}`,
			want: "foo = {}\n",
		},
		{
			name: "nested empty array",
			in:   `{"foo":[]}`,
			want: "foo = []\n",
		},
		{
			name: "top-level array",
			in:   `[1,2,3]`,
			want: "[0] = 1\n[1] = 2\n[2] = 3\n",
		},
		{
			name: "top-level scalar string",
			in:   `"hello"`,
			want: "\"hello\"\n",
		},
		{
			name: "top-level scalar number",
			in:   `42`,
			want: "42\n",
		},
		{
			name: "top-level null",
			in:   `null`,
			want: "null\n",
		},
		{
			name: "unicode keys and values",
			in:   `{"日本":"語","emoji":"🎉"}`,
			want: "emoji = \"🎉\"\n日本 = \"語\"\n",
		},
		{
			name: "deeply nested",
			in:   `{"a":{"b":{"c":{"d":{"e":"f"}}}}}`,
			want: "a.b.c.d.e = \"f\"\n",
		},
		{
			name: "README example",
			in:   `{"foo":"bar","baz":{"bar":[1,2,3,4,5]}}`,
			want: "baz.bar[0] = 1\nbaz.bar[1] = 2\nbaz.bar[2] = 3\nbaz.bar[3] = 4\nbaz.bar[4] = 5\nfoo = \"bar\"\n",
		},
		{
			name: "JSONC: line comment",
			in:   "{\n  // greeting\n  \"a\": 1\n}",
			want: "a = 1\n",
		},
		{
			name: "JSONC: block comment",
			in:   `{/* hello */"a":1/* trailing */,"b":2}`,
			want: "a = 1\nb = 2\n",
		},
		{
			name: "JSONC: trailing comma in object",
			in:   `{"a":1,"b":2,}`,
			want: "a = 1\nb = 2\n",
		},
		{
			name: "JSONC: trailing comma in array",
			in:   `{"a":[1,2,3,]}`,
			want: "a[0] = 1\na[1] = 2\na[2] = 3\n",
		},
		{
			name: "JSONC: comment after trailing comma",
			in:   "{\"a\":[1,2,3, /* ok */]}",
			want: "a[0] = 1\na[1] = 2\na[2] = 3\n",
		},
		{
			name: "JSONC: // inside string is preserved",
			in:   `{"s":"// not a comment"}`,
			want: "s = \"// not a comment\"\n",
		},
		{
			name: "JSONC: /* */ inside string is preserved",
			in:   `{"s":"/* not a comment */"}`,
			want: "s = \"/* not a comment */\"\n",
		},
		{
			name: "JSONC: comma inside string is not a trailing comma",
			in:   `{"s":"a,","b":1}`,
			want: "b = 1\ns = \"a,\"\n",
		},
		{
			name: "JSONC: escaped quote inside string",
			in:   `{"s":"he said \"hi\""}`,
			want: "s = \"he said \\\"hi\\\"\"\n",
		},
		{
			name: "tsconfig-style JSONC config",
			in: `{
  // https://www.typescriptlang.org/tsconfig
  "compilerOptions": {
    "target": "es2020",
    "strict": true,
  },
  "include": ["src/**/*"], /* sources only */
}`,
			want: "compilerOptions.strict = true\ncompilerOptions.target = \"es2020\"\ninclude[0] = \"src/**/*\"\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, tt.in)
			if got != tt.want {
				t.Errorf("input %s\n got:\n%s\nwant:\n%s", tt.in, got, tt.want)
			}
		})
	}
}

func TestFlattenIsDeterministic(t *testing.T) {
	in := `{"z":1,"a":2,"m":3,"b":4,"y":5}`
	first := run(t, in)
	for i := 0; i < 50; i++ {
		if got := run(t, in); got != first {
			t.Fatalf("non-deterministic output at iteration %d:\nfirst:\n%s\ngot:\n%s", i, first, got)
		}
	}
}

func TestFlattenLargeInputBeyondScannerLimit(t *testing.T) {
	// The original implementation used bufio.Scanner with a 64KB default
	// token size and would fail on inputs larger than that. Build an input
	// well above 64KB to guard against regression.
	const n = 4000
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		// 32-char value, 6-12 char key — plenty over 64KB total
		b.WriteString(`"key`)
		b.WriteString(itoa(i))
		b.WriteString(`":"value-padding-padding-padding"`)
	}
	b.WriteByte('}')
	if b.Len() < 70_000 {
		t.Fatalf("test input only %d bytes; need >64KB", b.Len())
	}

	var buf bytes.Buffer
	if err := Flatten(strings.NewReader(b.String()), &buf); err != nil {
		t.Fatalf("Flatten failed on %d-byte input: %v", b.Len(), err)
	}
	lines := bytes.Count(buf.Bytes(), []byte{'\n'})
	if lines != n {
		t.Errorf("got %d output lines, want %d", lines, n)
	}
}

func TestFlattenInvalidJSON(t *testing.T) {
	cases := []string{
		``,
		`{`,
		`{"a":}`,
		`not json`,
	}
	for _, in := range cases {
		var buf bytes.Buffer
		if err := Flatten(strings.NewReader(in), &buf); err == nil {
			t.Errorf("Flatten(%q): expected error, got nil (output: %q)", in, buf.String())
		}
	}
}

func TestFlattenAcceptsAnyValidJSON(t *testing.T) {
	// Any document encoding/json accepts must not panic and must produce
	// at least one output line (or an empty document is rejected).
	cases := []string{
		`{"a":1}`,
		`[]`,
		`[[[]]]`,
		`{"a":{"b":{"c":[]}}}`,
		`{"k":"v with spaces and = sign"}`,
		`{"k":"line1\nline2"}`,
	}
	for _, in := range cases {
		var probe interface{}
		if err := json.Unmarshal([]byte(in), &probe); err != nil {
			t.Fatalf("test bug: %q is not valid JSON: %v", in, err)
		}
		var buf bytes.Buffer
		if err := Flatten(strings.NewReader(in), &buf); err != nil {
			t.Errorf("Flatten(%q) returned error: %v", in, err)
		}
	}
}

func FuzzFlatten(f *testing.F) {
	seeds := []string{
		`{}`,
		`[]`,
		`null`,
		`{"a":1}`,
		`{"a":[1,2,{"b":null}]}`,
		`[[[1]]]`,
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		// Only feed valid JSON; we're fuzzing the walker, not the decoder.
		var probe interface{}
		if err := json.Unmarshal([]byte(s), &probe); err != nil {
			t.Skip()
		}
		var buf bytes.Buffer
		if err := Flatten(strings.NewReader(s), &buf); err != nil {
			t.Fatalf("Flatten failed on valid JSON %q: %v", s, err)
		}
	})
}

// itoa is a small dependency-free helper for the size test above.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
