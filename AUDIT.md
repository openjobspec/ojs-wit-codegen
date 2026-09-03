# Actor-based SRP and clean-code audit

## Summary

- WIT-001 remains complete: the exported AST and lexer stay in `ast.go` and `lexer.go`, separate from parser state and productions.
- Every remaining repository-local, programmatically verifiable finding (WIT-002 through WIT-007) is implemented.
- The refactor stays package-local and dependency-free. It adds no pass-through interfaces or abstraction layers.
- Exported APIs and types are unchanged. Existing valid WIT parsing and generated Go filenames, names, declaration order, formatting, and bytes are protected by characterization and exact golden tests.
- Intentional behavior fixes are limited to deterministic CLI side-effect order, deterministic rejection of invalid manually constructed ASTs, contextual EOF errors for unterminated malformed input, and propagation of write/format failures through existing error paths.
- Type validation uses file-scoped unseen/visiting/validated pointer state, so shared valid subtrees are checked once while active-pointer cycles still report their original contextual errors.

## Final finding status

| ID | status | implementation | programmatic evidence |
| --- | --- | --- | --- |
| WIT-001 | Complete, preserved | `internal/wit/ast.go` owns the exported model; `internal/wit/lexer.go` owns tokens and lexical grammar; `parser.go` owns syntactic state and productions. | `TestTokenizeCharacterization`, `TestTokenizeErrorCharacterization`, full package tests. |
| WIT-002 | Complete | Interface functions and world exports both use `parser.parseFunc`; `parseWorld` no longer contains a second signature grammar. | `TestInterfaceAndWorldUseSameFunctionGrammar`, `TestInterfaceAndWorldFunctionErrorsRemainIdentical`. |
| WIT-003 | Complete | `gen_go.go` owns file topology/final formatting, `render_go.go` owns declarations, `go_type.go` owns WIT-to-Go type policy, and `identifier.go` owns identifier policy. | `TestGenerateGoExhaustiveGoldenBytes` compares every generated file byte-for-byte; the original SHA-256 characterization remains in `TestGenerateGoBytesCharacterization`. |
| WIT-004 | Complete | CLI file writes and `wrote ...` lines use lexicographically sorted filenames; generated map contents are unchanged. | `TestCLIWriteOutputGolden` verifies exact output and file bytes; repeated CLI tests verify stable order. |
| WIT-005 | Complete | Private validation runs before generation and rejects nil nodes, ambiguous declarations, invalid type-field combinations, inconsistent result flags, and recursive type cycles. A file-scoped three-state pointer cache prevents repeated validation of shared DAG subtrees; only successfully validated nodes are memoized. The exported `Type` structure is unchanged. | `TestGenerateGoRejectsInvalidASTShapes` verifies deterministic errors; `TestTypeValidatorMemoizesSharedSubtreeDAG` proves one first visit per unique node across a depth-128 exponentially branching DAG; `TestTypeValidatorStillDetectsCycles` preserves contextual cycle detection and proves failed states are not cached; both generated-byte suites verify valid output is unchanged. |
| WIT-006 | Complete | Parser cursor reads are bounds-safe and every body/signature loop has a deliberate EOF exit with production context. Nested list, option, tuple, result, return, and terminator truncations are also contextual. | `TestParseUnterminatedConstructsReturnsContextualErrors`, `TestParseEveryExhaustiveFixtureTruncationNeverPanics`, `FuzzParseMalformedNeverPanics`. |
| WIT-007 | Complete | The unreachable `///` lexer branch was removed; the earlier `//` branch remains the sole owner of line-comment behavior. | `TestTokenizeTreatsDocCommentsAsLineComments`, `TestTokenizeDocCommentAtEOF`. |

## Additional error-path evidence

- `writeGeneratedFiles` returns `os.WriteFile` and stdout write failures to `main`, which uses the existing `die` path.
- `TestWriteGeneratedFilesReturnsFileErrorBeforeReportingSuccess` proves a failed file is not reported as written.
- `TestWriteGeneratedFilesReturnsOutputError` proves output write errors are returned.
- `TestGenerateGoReturnsFormattingErrors` proves `go/format` failures return through `GenerateGo` with no partial file map.

## Cohesive production ownership

| file | owner |
| --- | --- |
| `cmd/wit-go/main.go` | CLI flags, orchestration, deterministic filesystem/stdout side effects |
| `internal/wit/ast.go` | frozen exported parsed-model contract |
| `internal/wit/lexer.go` | lexical grammar and source-line tracking |
| `internal/wit/parser.go` | parser cursor and WIT productions |
| `internal/wit/gen_go.go` | generated-file topology and final formatting |
| `internal/wit/render_go.go` | Go declaration and signature rendering |
| `internal/wit/go_type.go` | WIT-to-Go type mapping policy |
| `internal/wit/identifier.go` | Go identifier policy |
| `internal/wit/validate.go` | private AST invariants before generation |

This is the narrowest split that gives each identified actor one concrete owner. Rendering was not decomposed into per-declaration files, and no interfaces were introduced, to guard against over-extraction.

## Compatibility and assumptions

- Stable CLI order means lexicographic filename order.
- Invalid AST validation covers states the parser cannot produce; it deliberately does not add semantic rules such as duplicate-declaration rejection that could reject currently accepted WIT.
- Validation treats pointer-shared `Type` nodes as immutable for the duration of one `validateFile` call, matching the existing synchronous generation contract.
- EOF diagnostic changes apply only to unambiguous unterminated malformed input. Existing characterized non-EOF parser errors and lexer errors remain exact.
- The exhaustive WIT fixture covers all supported builtin mappings, aliases, lists, options, empty/non-empty tuples, result forms, records, payload/no-payload variants, interface functions, world imports, and world exports.
- No dependencies, exported declarations, CLI flags, normal success-line format, generated contents, staging state, commits, or stash entries were changed.

## Final verification

| gate | result |
| --- | --- |
| `GOWORK=off GOFLAGS=-mod=readonly go test ./... -race` | Passed |
| `GOWORK=off GOFLAGS=-mod=readonly go vet ./...` | Passed |
| `GOWORK=off GOFLAGS=-mod=readonly go test ./... -run Golden -count=1` | Passed |
| validation error, shared-DAG, and cycle regression tests | Passed |
| CLI golden/error tests repeated 50 times | Passed |
| `FuzzParseMalformedNeverPanics` smoke run | Passed: 78,296 executions |
| `git diff --check` | Passed |
| index/stash preservation | Passed: index empty; `copilot-first-pass-backup` unchanged |

## Remaining

No repository-local, programmatically verifiable finding from this audit remains deferred.
