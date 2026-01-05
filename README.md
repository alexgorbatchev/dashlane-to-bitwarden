# Dashlane to Bitwarden Converter

A simple tool to convert Dashlane CSV exports into a Bitwarden-compatible JSON import file.

> [!NOTE]
> 🔒 **100% Local & Private** — This tool runs entirely on your computer. No data is ever sent to any server, no network requests are made, and no information leaves your machine. Your passwords stay yours.

## What It Does

This tool converts the following Dashlane export files into a single Bitwarden import file:

| Dashlane File | Bitwarden Item Type |
|---------------|---------------------|
| `credentials.csv` | Login |
| `securenotes.csv` | Secure Note |
| `payments.csv` (cards) | Card |
| `payments.csv` (bank accounts) | Secure Note with fields |
| `personalInfo.csv` | Identity |
| `ids.csv` | Identity (with passport/license/SSN) |

## Installation

Download the latest binary for your platform from the [Releases](../../releases) page.

## Usage

### 1. Export Your Data from Dashlane

1. Open Dashlane
2. Go to **Settings** → **Export data**
3. Export each category as CSV (or download as a single `.zip` file)

### 2. Run the Converter

```bash
./dashlane-to-bitwarden <input> <output-file>
```

**Arguments:**
- `input` - Directory or `.zip` file containing Dashlane CSV exports
- `output-file` - Output JSON file path

**Examples:**

```bash
# From a directory
./dashlane-to-bitwarden ~/Downloads/dashlane-export bitwarden_export.json

# From a zip file
./dashlane-to-bitwarden ~/Downloads/dashlane-export.zip bitwarden_export.json
```

Check the version:

```bash
./dashlane-to-bitwarden --version
```

### 3. Import into Bitwarden

1. Find the generated JSON file
2. Open Bitwarden
3. Go to **Tools** → **Import data**
4. Select **Bitwarden (json)** as the format
5. Upload the JSON file

## Development

### Prerequisites

- [Go](https://go.dev) 1.21 or later

### Build from Source

```bash
go mod tidy
go build -o dashlane-to-bitwarden
```

### Run without Building

```bash
go run main.go <input> <output-file>
```

## Project Structure

```
├── main.go            # Main converter code
├── main_test.go       # Test suite
├── go.mod             # Go module file
└── .github/workflows/ # CI/CD workflows
```

## Releases

Pre-built binaries are available on the [Releases](../../releases) page for:
- Linux (amd64, arm64)
- macOS (amd64, arm64/Apple Silicon)
- Windows (amd64)

### Creating a New Release

To create a new release, push a version tag:

```bash
git tag v1.0.0
git push origin v1.0.0
```

GitHub Actions will automatically build binaries for all platforms and create a release.

## Notes

- Missing CSV files will be skipped automatically
- Supports reading from a directory or a `.zip` file
- Items are organized into folders (Logins, Cards, Bank Accounts, Identities, IDs, Secure Notes)
- Extra username fields from Dashlane are preserved as custom fields
- Bank account details (routing/account numbers) are stored as hidden custom fields

## Security

⚠️ **Important**: The export files contain sensitive data in plain text. Make sure to:
- Delete the CSV and JSON files after importing
- Never commit these files to version control
- Use this tool on a trusted device
