---
name: dashlane-to-bitwarden
description: Convert a local Dashlane CSV directory or ZIP archive into a Bitwarden JSON import file.
author: alexgorbatchev
metadata:
  created_on: 2026-10-14 15:28
  last_modified: 2026-12-16 05:38
  status: current
---

# Usage

```sh
dashlane-to-bitwarden export convert ~/Downloads/dashlane-export.zip bitwarden-export.json
AGENT=1 dashlane-to-bitwarden ~/Downloads/dashlane-export bitwarden-export.json
```

`dashlane-to-bitwarden <INPUT> <OUTPUT>` and `dashlane-to-bitwarden export convert <INPUT> <OUTPUT>` are equivalent; `dashlane-to-bitwarden export` alone requires `convert`. INPUT is an existing directory or a `.zip` file (any case). An input directory named `export`, `skill`, `completion` or `help` must be written as a path such as `./export`, or it is parsed as that subcommand.

OUTPUT's parent directories are created, and an existing file is replaced atomically only after conversion succeeds. A symlinked OUTPUT keeps its link and replaces the target; a device or pipe such as `/dev/stdout` receives the JSON directly, followed by the summary when both go to stdout. OUTPUT cannot be one of the source export files. No source file is modified.

The JSON is unencrypted, so treat it as a secret. On Unix it is created with mode 0600 (subject to umask); Windows uses the temporary-file default ACL. Summaries and errors never contain credentials. Conversion makes no network requests.

Inputs: credentials.csv, payments.csv, personalInfo.csv, ids.csv and securenotes.csv, at any depth in a ZIP; two ZIP entries with the same recognized name are an ambiguity error. Missing or empty files are skipped. Invalid UTF-8, unequal row widths, unterminated quotes, duplicate columns and read failures abort before OUTPUT is touched.

Output: folders Logins, Cards, Bank Accounts, Identities, IDs and Secure Notes. Payment rows other than payment_card and bank, and personalInfo rows other than name, are skipped. Values are copied exactly, with empty optional values as null. Every folder and item gets a fresh UUID, so importing twice creates duplicates.

`AGENT=1` (`true`, `yes`) prints one compact JSON summary with `output`, `items`, `logins`, `cards`, `identities`, `secure_notes` and `skipped` (missing or empty file names). Errors go to stderr once, prefixed `ERR:` in agent mode or `[ERROR]` otherwise. Exit 0 on success; 1 for missing arguments, conversion errors and I/O failures, including a stdout failure after OUTPUT was already written; 2 for other usage errors.

Other commands: `--version`, `-v` (bool, default false; also `-version` as the first argument) prints the raw version; `--help`, `-h` (bool, default false) on every command; `dashlane-to-bitwarden help`; `dashlane-to-bitwarden completion`; `dashlane-to-bitwarden skill` prints the skill install command; `dashlane-to-bitwarden skill install <dir>` Git-installs the skill into `<dir>/dashlane-to-bitwarden`, refusing an existing one, and prints `installed: <path>`.

Binaries for Linux, macOS and Windows (amd64, arm64) are on [GitHub Releases](https://github.com/alexgorbatchev/dashlane-to-bitwarden/releases).

## Contributing fixes

When you verify a bug in this tool or a mismatch between this skill and the tool, fix it in
<https://github.com/alexgorbatchev/dashlane-to-bitwarden> with a regression test that fails without the fix, and open a
pull request. Use a minimal sanitized reproduction; keep raw logs, transcripts, credentials, private
endpoints and caller data out of the pull request.
