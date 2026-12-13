# Zog

Zog is a Zod-inspired schema validation and parsing library for Go. Users define chainable schemas (`z.String().Required().Min(3)`) and use them to `Parse` loosely typed input into Go values or `Validate` values that are already typed.

## What we care about

In this order. When two of these conflict, the higher one wins.

### 1. A nice human API

The public API is the product. It should read naturally, be hard to misuse, and feel consistent across every schema type. If a feature can't be expressed cleanly for users, rethink the feature before adding it.

### 2. Performance

Zog runs in hot paths (HTTP handlers, JSON decoding). Be mindful of allocations, reflection, and work done per parse. Schema definition can be slow; parsing and validating should be fast.

### 3. Internal readability and maintainability

Keep internals simple and consistent with the surrounding code. Do not add abstraction that isn't needed today.

## A note on approach

Understand the real constraint, then make the smallest change that makes the correct behavior unsurprising. Fight scope creep. These are good defaults, not hard rules; the developer's preferences override anything here.

## Where code lives

- `zog` (root): the main user-facing API. One file per schema type (`string.go`, `struct.go`, ...).
- `conf`: user-facing configuration (coercers, issue formatting).
- `zconst`: constants, both internal and user-facing.
- `pkgs/internals`: code for internal use. It is importable but has no stability guarantees, so experimental APIs often live here first. See [docs/docs/packages/internals.md](docs/docs/packages/internals.md).
- `pkgs/zss`: Zog Schema Serialization and JSON Schema conversion.
- Optional packages, which non-test code in the root `zog` package must never import: `zhttp`, `zenv`, `parsers/zjson`, `i18n`.
- `docs/`: the Docusaurus site for [zog.dev](https://zog.dev). Read [core design decisions](docs/docs/philosophy/core-design-decisions.md) and [panics](docs/docs/philosophy/panics.md) before changing behavior.

## Testing

- **We test ALL external-facing APIs, even when it is repetitive.** Every public method on every schema gets its own test. Cover both `Parse` and `Validate` paths.
- Parse tests go in `{file}_test.go` and validate tests in `{file}_validate_test.go`.
- Name tests `Test{API}{Description}`, for example `TestStringRequired` or `TestValidateStringRequired`.
- Aim for 100% coverage. `make test-cover` lists any function below 100%.
- Commands: `go test ./...` (or `make test`) and `make lint`.

## Documentation

User-facing API changes need a matching update in `docs/docs`. Document what users need to know, not implementation details.

## Pull requests

- Never open a PR unless asked.
- Use conventional commit titles (`feat:`, `fix:`, `docs:`, `test:`, `feat!:` for breaking changes). release-please generates the changelog from them.
- Always put `[v]` right after the type prefix: `feat: [v] add Strict() to struct schemas`.
