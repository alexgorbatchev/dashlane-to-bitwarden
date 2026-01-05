package main

import (
	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// version is set at build time via -ldflags
var version = "dev"

// ---------------------------------------------------------
// BITWARDEN TYPES
// ---------------------------------------------------------

type BitwardenExport struct {
	Encrypted bool     `json:"encrypted"`
	Folders   []Folder `json:"folders"`
	Items     []Item   `json:"items"`
}

type Folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Item struct {
	ID             string          `json:"id"`
	OrganizationID *string         `json:"organizationId"`
	FolderID       *string         `json:"folderId"`
	Type           ItemType        `json:"type"`
	Name           string          `json:"name"`
	Notes          *string         `json:"notes"`
	Favorite       bool            `json:"favorite"`
	Login          *LoginData      `json:"login,omitempty"`
	SecureNote     *SecureNoteData `json:"secureNote,omitempty"`
	Card           *CardData       `json:"card,omitempty"`
	Identity       *IdentityData   `json:"identity,omitempty"`
	Fields         []CustomField   `json:"fields,omitempty"`
	Reprompt       int             `json:"reprompt"`
}

type ItemType int

const (
	ItemTypeLogin      ItemType = 1
	ItemTypeSecureNote ItemType = 2
	ItemTypeCard       ItemType = 3
	ItemTypeIdentity   ItemType = 4
)

type LoginData struct {
	Username *string    `json:"username"`
	Password *string    `json:"password"`
	TOTP     *string    `json:"totp"`
	URIs     []LoginURI `json:"uris"`
}

type LoginURI struct {
	Match *int   `json:"match"`
	URI   string `json:"uri"`
}

type CardData struct {
	CardholderName *string `json:"cardholderName"`
	Brand          *string `json:"brand"`
	Number         *string `json:"number"`
	ExpMonth       *string `json:"expMonth"`
	ExpYear        *string `json:"expYear"`
	Code           *string `json:"code"`
}

type IdentityData struct {
	Title          *string `json:"title"`
	FirstName      *string `json:"firstName"`
	MiddleName     *string `json:"middleName"`
	LastName       *string `json:"lastName"`
	Address1       *string `json:"address1"`
	Address2       *string `json:"address2"`
	City           *string `json:"city"`
	State          *string `json:"state"`
	PostalCode     *string `json:"postalCode"`
	Country        *string `json:"country"`
	Company        *string `json:"company"`
	Email          *string `json:"email"`
	Phone          *string `json:"phone"`
	SSN            *string `json:"ssn"`
	Username       *string `json:"username"`
	PassportNumber *string `json:"passportNumber"`
	LicenseNumber  *string `json:"licenseNumber"`
}

type SecureNoteData struct {
	Type int `json:"type"`
}

type CustomField struct {
	Name     string          `json:"name"`
	Value    string          `json:"value"`
	Type     CustomFieldType `json:"type"`
	LinkedID *string         `json:"linkedId"`
}

type CustomFieldType int

const (
	CustomFieldTypeText   CustomFieldType = 0
	CustomFieldTypeHidden CustomFieldType = 1
)

// ---------------------------------------------------------
// HELPERS
// ---------------------------------------------------------

var inputPath string
var outputPath string
var zipReader *zip.ReadCloser

func resolvePath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	cwd, err := os.Getwd()
	if err != nil {
		return p
	}
	return filepath.Join(cwd, p)
}

func parseCSV(fileName string) ([]map[string]string, error) {
	var reader *csv.Reader

	if zipReader != nil {
		// Read from zip file
		var file io.ReadCloser
		for _, f := range zipReader.File {
			// Match filename, handling nested paths in zip
			if filepath.Base(f.Name) == fileName {
				var err error
				file, err = f.Open()
				if err != nil {
					return nil, err
				}
				defer file.Close()
				break
			}
		}
		if file == nil {
			fmt.Printf("  ⏭️  Skipping %s (not found)\n", fileName)
			return nil, nil
		}
		reader = csv.NewReader(file)
	} else {
		// Read from directory
		filePath := filepath.Join(inputPath, fileName)
		file, err := os.Open(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("  ⏭️  Skipping %s (not found)\n", fileName)
				return nil, nil
			}
			return nil, err
		}
		defer file.Close()
		reader = csv.NewReader(file)
	}

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		fmt.Printf("  ⏭️  Skipping %s (empty)\n", fileName)
		return nil, nil
	}

	headers := records[0]
	var results []map[string]string

	for _, record := range records[1:] {
		row := make(map[string]string)
		for i, header := range headers {
			if i < len(record) {
				row[header] = record[i]
			}
		}
		results = append(results, row)
	}

	fmt.Printf("  ✓ Loaded %s (%d rows)\n", fileName, len(results))
	return results, nil
}

func str(val string) *string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func strVal(val string) string {
	return strings.TrimSpace(val)
}

func makeItem(itemType ItemType, name string, folderID *string) Item {
	itemName := name
	if itemName == "" {
		itemName = "Unnamed"
	}
	return Item{
		ID:             uuid.New().String(),
		OrganizationID: nil,
		FolderID:       folderID,
		Type:           itemType,
		Name:           itemName,
		Notes:          nil,
		Favorite:       false,
		Reprompt:       0,
	}
}

// ---------------------------------------------------------
// CONVERTERS
// ---------------------------------------------------------

func convertCredentials(folderID *string) []Item {
	rows, err := parseCSV("credentials.csv")
	if err != nil {
		fmt.Printf("Error parsing credentials.csv: %v\n", err)
		return nil
	}

	var items []Item
	for _, row := range rows {
		name := row["title"]
		if name == "" {
			name = row["url"]
		}
		if name == "" {
			name = "Login"
		}

		item := makeItem(ItemTypeLogin, name, folderID)
		item.Notes = str(row["note"])

		var uris []LoginURI
		if url := row["url"]; url != "" {
			uris = append(uris, LoginURI{Match: nil, URI: url})
		}

		item.Login = &LoginData{
			Username: str(row["username"]),
			Password: str(row["password"]),
			TOTP:     str(row["otpUrl"]),
			URIs:     uris,
		}

		// Add extra usernames as custom fields
		var fields []CustomField
		if username2 := row["username2"]; username2 != "" {
			fields = append(fields, CustomField{Name: "username2", Value: username2, Type: CustomFieldTypeText, LinkedID: nil})
		}
		if username3 := row["username3"]; username3 != "" {
			fields = append(fields, CustomField{Name: "username3", Value: username3, Type: CustomFieldTypeText, LinkedID: nil})
		}
		if len(fields) > 0 {
			item.Fields = fields
		}

		items = append(items, item)
	}

	return items
}

func convertSecureNotes(folderID *string) []Item {
	rows, err := parseCSV("securenotes.csv")
	if err != nil {
		fmt.Printf("Error parsing securenotes.csv: %v\n", err)
		return nil
	}

	var items []Item
	for _, row := range rows {
		name := row["title"]
		if name == "" {
			name = "Secure Note"
		}

		item := makeItem(ItemTypeSecureNote, name, folderID)
		item.Notes = str(row["note"])
		item.SecureNote = &SecureNoteData{Type: 0}

		items = append(items, item)
	}

	return items
}

func convertCards(folderID *string) []Item {
	rows, err := parseCSV("payments.csv")
	if err != nil {
		fmt.Printf("Error parsing payments.csv: %v\n", err)
		return nil
	}

	var items []Item
	for _, row := range rows {
		if row["type"] != "payment_card" {
			continue
		}

		name := row["name"]
		if name == "" {
			name = row["account_name"]
		}
		if name == "" {
			name = "Card"
		}

		item := makeItem(ItemTypeCard, name, folderID)
		item.Notes = str(row["note"])
		item.Card = &CardData{
			CardholderName: str(row["account_holder"]),
			Brand:          str(row["issuing_bank"]),
			Number:         str(row["cc_number"]),
			ExpMonth:       str(row["expiration_month"]),
			ExpYear:        str(row["expiration_year"]),
			Code:           str(row["code"]),
		}

		items = append(items, item)
	}

	return items
}

func convertBankAccounts(folderID *string) []Item {
	rows, err := parseCSV("payments.csv")
	if err != nil {
		fmt.Printf("Error parsing payments.csv: %v\n", err)
		return nil
	}

	var items []Item
	for _, row := range rows {
		if row["type"] != "bank" {
			continue
		}

		name := row["account_name"]
		if name == "" {
			name = "Bank Account"
		}

		item := makeItem(ItemTypeSecureNote, name, folderID)
		item.SecureNote = &SecureNoteData{Type: 0}
		item.Fields = []CustomField{
			{Name: "Account Holder", Value: strVal(row["account_holder"]), Type: CustomFieldTypeText, LinkedID: nil},
			{Name: "Routing Number", Value: strVal(row["routing_number"]), Type: CustomFieldTypeHidden, LinkedID: nil},
			{Name: "Account Number", Value: strVal(row["account_number"]), Type: CustomFieldTypeHidden, LinkedID: nil},
			{Name: "Bank", Value: strVal(row["issuing_bank"]), Type: CustomFieldTypeText, LinkedID: nil},
			{Name: "Country", Value: strVal(row["country"]), Type: CustomFieldTypeText, LinkedID: nil},
		}
		if note := row["note"]; note != "" {
			item.Notes = &note
		}

		items = append(items, item)
	}

	return items
}

func convertIdentities(folderID *string) []Item {
	rows, err := parseCSV("personalInfo.csv")
	if err != nil {
		fmt.Printf("Error parsing personalInfo.csv: %v\n", err)
		return nil
	}

	var items []Item
	for _, row := range rows {
		if row["type"] != "name" {
			continue
		}

		var nameParts []string
		if fn := row["first_name"]; fn != "" {
			nameParts = append(nameParts, fn)
		}
		if ln := row["last_name"]; ln != "" {
			nameParts = append(nameParts, ln)
		}

		name := strings.Join(nameParts, " ")
		if name == "" {
			name = row["item_name"]
		}
		if name == "" {
			name = "Identity"
		}

		item := makeItem(ItemTypeIdentity, name, folderID)
		item.Identity = &IdentityData{
			Title:          str(row["title"]),
			FirstName:      str(row["first_name"]),
			MiddleName:     str(row["middle_name"]),
			LastName:       str(row["last_name"]),
			Address1:       str(row["address"]),
			Address2:       nil,
			City:           str(row["city"]),
			State:          str(row["state"]),
			PostalCode:     str(row["zip"]),
			Country:        str(row["country"]),
			Company:        nil,
			Email:          str(row["email"]),
			Phone:          str(row["phone_number"]),
			SSN:            nil,
			Username:       str(row["login"]),
			PassportNumber: nil,
			LicenseNumber:  nil,
		}

		items = append(items, item)
	}

	return items
}

func convertIDs(folderID *string) []Item {
	rows, err := parseCSV("ids.csv")
	if err != nil {
		fmt.Printf("Error parsing ids.csv: %v\n", err)
		return nil
	}

	var items []Item
	for _, row := range rows {
		name := row["name"]
		if name == "" {
			name = fmt.Sprintf("%s - %s", row["type"], row["number"])
		}

		item := makeItem(ItemTypeIdentity, name, folderID)

		var ssn, passportNumber, licenseNumber *string
		switch row["type"] {
		case "social_security":
			ssn = str(row["number"])
		case "passport":
			passportNumber = str(row["number"])
		case "license":
			licenseNumber = str(row["number"])
		}

		item.Identity = &IdentityData{
			Title:          nil,
			FirstName:      nil,
			MiddleName:     nil,
			LastName:       nil,
			Address1:       nil,
			Address2:       nil,
			City:           nil,
			State:          str(row["state"]),
			PostalCode:     nil,
			Country:        str(row["place_of_issue"]),
			Company:        nil,
			Email:          nil,
			Phone:          nil,
			SSN:            ssn,
			Username:       nil,
			PassportNumber: passportNumber,
			LicenseNumber:  licenseNumber,
		}

		// Add dates as custom fields
		var fields []CustomField
		if issueDate := row["issue_date"]; issueDate != "" {
			fields = append(fields, CustomField{Name: "Issue Date", Value: issueDate, Type: CustomFieldTypeText, LinkedID: nil})
		}
		if expDate := row["expiration_date"]; expDate != "" {
			fields = append(fields, CustomField{Name: "Expiration Date", Value: expDate, Type: CustomFieldTypeText, LinkedID: nil})
		}
		if len(fields) > 0 {
			item.Fields = fields
		}

		items = append(items, item)
	}

	return items
}

// ---------------------------------------------------------
// MAIN
// ---------------------------------------------------------

func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.BoolVar(showVersion, "v", false, "Print version and exit (shorthand)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <input> <output-file>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Arguments:\n")
		fmt.Fprintf(os.Stderr, "  input        Directory or .zip file containing Dashlane CSV exports\n")
		fmt.Fprintf(os.Stderr, "  output-file  Output JSON file path\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		os.Exit(0)
	}

	// Parse positional arguments
	args := flag.Args()
	if len(args) < 2 {
		flag.Usage()
		os.Exit(1)
	}
	inputPath = resolvePath(args[0])
	outputPath = resolvePath(args[1])

	// Check if input is a zip file
	if strings.HasSuffix(strings.ToLower(inputPath), ".zip") {
		var err error
		zipReader, err = zip.OpenReader(inputPath)
		if err != nil {
			fmt.Printf("Error opening zip file: %v\n", err)
			os.Exit(1)
		}
		defer zipReader.Close()
	}

	folders := []Folder{
		{ID: uuid.New().String(), Name: "Logins"},
		{ID: uuid.New().String(), Name: "Cards"},
		{ID: uuid.New().String(), Name: "Bank Accounts"},
		{ID: uuid.New().String(), Name: "Identities"},
		{ID: uuid.New().String(), Name: "IDs"},
		{ID: uuid.New().String(), Name: "Secure Notes"},
	}

	folderMap := make(map[string]string)
	for _, f := range folders {
		folderMap[f.Name] = f.ID
	}

	getFolderID := func(name string) *string {
		if id, ok := folderMap[name]; ok {
			return &id
		}
		return nil
	}

	fmt.Printf("📂 Source: %s\n", inputPath)

	var items []Item
	items = append(items, convertCredentials(getFolderID("Logins"))...)
	items = append(items, convertCards(getFolderID("Cards"))...)
	items = append(items, convertBankAccounts(getFolderID("Bank Accounts"))...)
	items = append(items, convertIdentities(getFolderID("Identities"))...)
	items = append(items, convertIDs(getFolderID("IDs"))...)
	items = append(items, convertSecureNotes(getFolderID("Secure Notes"))...)

	exportData := BitwardenExport{
		Encrypted: false,
		Folders:   folders,
		Items:     items,
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		fmt.Printf("Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	jsonData, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Created: %s\n", outputPath)

	// Count items by type
	var logins, cards, identities, secureNotes int
	for _, item := range items {
		switch item.Type {
		case ItemTypeLogin:
			logins++
		case ItemTypeCard:
			cards++
		case ItemTypeIdentity:
			identities++
		case ItemTypeSecureNote:
			secureNotes++
		}
	}

	fmt.Printf("  - Logins: %d\n", logins)
	fmt.Printf("  - Cards: %d\n", cards)
	fmt.Printf("  - Identities: %d\n", identities)
	fmt.Printf("  - Secure Notes: %d\n", secureNotes)
}
