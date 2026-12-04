---
created_on: 2026-10-14 15:29
last_modified: 2026-11-30 13:00
status: current
---

# dashlane-to-bitwarden

Local Dashlane CSV/ZIP conversion to unencrypted Bitwarden JSON. The last Go implementation is on the `go-legacy` branch.

## Commands

- Prepare development dependencies: `just setup`.
- Build: `just build`, producing `bin/dashlane-to-bitwarden`.
- Run: `just run export convert <input> <output>`; agent mode: `just run-ai export convert <input> <output>`.
- Test: `just test`; format: `just fmt`; lint: `just lint`; coverage: `just coverage`.
- Full gate: `just check` (formatting, strict Clippy, tests, at least 90% line and function coverage). CI (`.github/workflows/ci.yml`) runs it on Linux for pull requests and pushes to `main`.

## Conversion and file contracts

- Use native csv readers, zip archive APIs, UUID generation, Serde serialization, and tempfile atomic persistence. Preserve recognized category mappings and folder references.
- Preserve credential and note values exactly, including whitespace; use null only for empty optional fields. Keep unknown ID type/number values in custom fields rather than losing them.
- Propagate source read/parse failures, including a file that ends inside a quoted field; the csv crate accepts that silently, so `input.rs` appends an end marker and requires it back. Parse every category before staging output. Reject duplicate CSV columns and ambiguous recognized basenames across ZIP paths.
- Keep output staging in the destination directory, owner-only on Unix, and sync the file before atomic replacement. Never truncate an existing destination before successful conversion; reject destinations that resolve to source export files. Resolve a symlinked destination and replace its target; write to existing devices and pipes directly.
- Keep credentials out of logs, summaries, diagnostics, tests using real data, and debug representations. Use synthetic fixtures. Conversion has no network access or external subprocess dependencies.
- Keep one error-reporting boundary in `entry`; output-write failures are errors even after a completed file replacement. Display paths through the shared home-folding helper.
- Update `skills/dashlane-to-bitwarden/SKILL.md` and its `last_modified` in the same change whenever commands, arguments, flags, defaults, environments, formats, output, or side effects change. Verify against the live native command metadata.
- For executable behavior changes, add or update meaningful behavioral tests and apply the coverage scope and metrics in the `programming` skill. Disable behavior to prove its regression test fails, restore the implementation, and rerun the gate.
- Keep temporary evidence under `.tmp/` and task progress outside agent instructions. Scope formatters to owned files.
- Never publish releases, tags, packages, or deployments without explicit authorization. The canonical Go repository URLs do not establish Rust release availability.

## Compatibility

- Keep the positional `<input> <output>` form, `-v`/`-version`/`--version`, the report of loaded and skipped source files, and the JSON item field order used by the Go releases. Exit 1 for missing arguments and failures, 2 for other usage errors.
- A bare input named like a subcommand (`export`, `skill`, `completion`, `help`) is parsed as that subcommand; document the `./export` form rather than adding an argv parser.

## Releases

- Push an annotated `v<version>` tag whose message holds the release notes. `.github/workflows/release.yml` checks it against the binary version and publishes six archives plus `checksums.txt`.
- Archives are named `dashlane-to-bitwarden-<os>-<arch>.tar.gz` (`.zip` on Windows) with Go platform names. Keep these names: download links use them.
