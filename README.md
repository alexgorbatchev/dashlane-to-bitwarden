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

## Prerequisites

- [Bun](https://bun.sh) runtime installed

## Usage

### 1. Export Your Data from Dashlane

1. Open Dashlane
2. Go to **Settings** → **Export data**
3. Export each category as CSV
4. Place all exported CSV files in the `1-input/` folder

### 2. Install Dependencies

```bash
bun install
```

### 3. Run the Converter

```bash
bun run src/index.ts
```

### 4. Import into Bitwarden

1. Find the generated `bitwarden_export.json` in the `2-output/` folder
2. Open Bitwarden
3. Go to **Tools** → **Import data**
4. Select **Bitwarden (json)** as the format
5. Upload the `bitwarden_export.json` file

## Folder Structure

```
├── 1-input/           # Place your Dashlane CSV exports here
│   ├── credentials.csv
│   ├── securenotes.csv
│   ├── payments.csv
│   ├── personalInfo.csv
│   └── ids.csv
├── 2-output/          # Bitwarden import file will be created here
│   └── bitwarden_export.json
└── src/
    └── index.ts
```

## Notes

- Files that don't exist in `1-input/` will be skipped automatically
- Items are organized into folders (Logins, Cards, Bank Accounts, Identities, IDs, Secure Notes)
- Extra username fields from Dashlane are preserved as custom fields
- Bank account details (routing/account numbers) are stored as hidden custom fields

## Security

⚠️ **Important**: The export files contain sensitive data in plain text. Make sure to:
- Delete the CSV and JSON files after importing
- Never commit these files to version control
- Use this tool on a trusted device
