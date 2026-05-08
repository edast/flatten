# flatten

A small command-line utility that flattens a JSON document into `key = value`
lines. Useful for diffing two structurally-different JSON documents with
ordinary text tools.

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
foo = bar
```

Or pass one or more files:

```sh
$ flatten sample.json other.json
```

Diff two documents:

```sh
$ diff <(flatten a.json) <(flatten b.json)
```

## Output rules

- Object keys are joined with `.`: `parent.child`.
- Array elements use bracket-index notation: `parent[0]`, `parent[1]`.
- Output is sorted lexicographically, so two equivalent inputs produce
  identical output regardless of object key order in the source.
- Numbers preserve full precision (the JSON decoder is configured with
  `UseNumber`, so `9007199254740993` stays exact).
- `null`, `true`, `false` are written as such.
- Empty containers are emitted as `key = {}` or `key = []`.
- Top-level scalars (`42`, `"hi"`, `null`) are printed as the value alone.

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
