# flatten

A small command-line utility that flattens a JSON (or JSONC) document into
`key = value` lines so two configs can be compared with ordinary text tools.

## Why

JSON is hard to diff. Different key order, nested objects, and arrays mean
that two equivalent documents can produce a noisy `diff(1)` output, while
two genuinely different ones can be hard to read. `flatten` produces a
canonical, sorted, line-oriented form that makes the comparison obvious:

```sh
$ diff <(flatten a.json) <(flatten b.json)
```

That's the whole point of the tool. It is intentionally not a Swiss-army
knife — there is no built-in diff, no JSON-rewriting, no query language.

## Install

```sh
go install github.com/edast/flatten@latest
```

Or build from a checkout:

```sh
go build -o flatten .
```

## Usage

Read from stdin:

```sh
$ echo '{"foo":"bar","baz":{"bar":[1,2,3]}}' | flatten
baz.bar[0] = 1
baz.bar[1] = 2
baz.bar[2] = 3
foo = "bar"
```

Or pass one or more files:

```sh
$ flatten sample.json other.json
```

## Output rules

- Object keys are joined with `.`: `parent.child`.
- Array elements use bracket-index notation: `parent[0]`, `parent[1]`.
- Output is sorted lexicographically, so two equivalent inputs produce
  identical output regardless of source key order.
- **String values are quoted**: `"8080"` and `8080` produce different
  output, as do `"true"` and `true`. Embedded newlines, tabs, and quotes
  inside strings are escaped (via Go's `strconv.Quote`) so a single value
  always occupies a single line.
- Numbers preserve full precision (`json.Decoder.UseNumber`), so
  `9007199254740993` stays exact.
- `null`, `true`, `false` are written as bare words.
- Empty containers are emitted as `key = {}` or `key = []`.
- Top-level scalars are printed as the value alone.

## JSONC support

Real-world configs (`tsconfig.json`, VSCode `settings.json`, `.eslintrc`,
many others) are technically JSONC. `flatten` accepts:

- `// line` comments
- `/* block */` comments
- Trailing commas in objects and arrays

Plain JSON without any of these is unaffected. There are no flags — JSONC
is a strict superset, and the preprocessor is a no-op on standard JSON.

```sh
$ flatten tsconfig.json
compilerOptions.strict = true
compilerOptions.target = "es2020"
include[0] = "src/**/*"
```

## Library

The flattener is also importable:

```go
import "github.com/edast/flatten/flatten"

flatten.Flatten(os.Stdin, os.Stdout)
```

## Development

```sh
go test ./...
go test ./flatten -fuzz=FuzzFlatten -fuzztime=30s
```

## License

MIT — see [LICENSE](LICENSE).
