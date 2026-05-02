# jdp-go

Go library and CLI for parsing **Jenkins Declarative Pipeline** (`Jenkinsfile`) into an AST and running the same style of checks as [rtyler/jdp](https://github.com/rtyler/jdp) (Rust + Pest).

This is **not** a full Groovy parser: `script { }` and `when { expression { } }` bodies are stored as opaque text, matching upstream behavior.

## Requirements

- Go 1.22+

## Usage

### Library

```go
import (
    "jdp-go/parser"
    "jdp-go/validator"
)

src := readJenkinsfile()
tree, err := parser.Parse(src)
if err != nil {
    // syntax / structure error
}
if err := validator.Validate(src, tree); err != nil {
    // declarative rules: one agent, one stages, each stage has steps|parallel|nested stages
}
// inspect tree (*ast.Pipeline)
```

Packages:

- **`ast`** — `Pipeline`, directives, `Stage`, `Step`, `When`, etc.
- **`parser`** — `Parse(string) (*ast.Pipeline, error)`
- **`validator`** — `Validate(src string, p *ast.Pipeline) error`

### CLI

```bash
go run ./cmd/jdp check path/to/Jenkinsfile
```

Exit code `0` if parse + validate succeed; non-zero otherwise.

## Development

```bash
go test ./...
```

Golden tests walk `testdata/jdp/valid/**/Jenkinsfile` (must pass) and `testdata/jdp/invalid/**/Jenkinsfile` (must fail parse or validate), aligned with upstream `data/`.

## License

Upstream jdp is LGPL-3.0+. If you redistribute combined work, respect that license for the original grammar/tests lineage; this Go port’s license is your choice unless you copy LGPL sources verbatim.
