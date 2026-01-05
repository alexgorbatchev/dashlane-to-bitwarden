package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// ---------------------------------------------------------
// TEST FIXTURES
// ---------------------------------------------------------

func setupTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create credentials.csv
	credentialsCSV := `username,username2,username3,title,password,note,url,category,otpUrl
john@example.com,,,Example Site,secret123,My note,https://example.com,,
jane@example.com,secondary,,Another Site,pass456,,https://another.com,,otpauth://totp/test
,,,No Username,nopass,,https://nouser.com,,`
	os.WriteFile(filepath.Join(dir, "credentials.csv"), []byte(credentialsCSV), 0644)

	// Create securenotes.csv
	securenotesCSV := `title,note,category
My Secret Note,This is a secret note,
Another Note,Another secret,`
	os.WriteFile(filepath.Join(dir, "securenotes.csv"), []byte(securenotesCSV), 0644)

	// Create payments.csv
	paymentsCSV := `type,account_name,account_holder,cc_number,code,expiration_month,expiration_year,routing_number,account_number,country,issuing_bank,note,name
payment_card,My Card,John Doe,4111111111111111,123,12,2025,,,US,VISA,,Personal Card
bank,Checking,John Doe,,,,,021000021,123456789,US,Chase,,`
	os.WriteFile(filepath.Join(dir, "payments.csv"), []byte(paymentsCSV), 0644)

	// Create personalInfo.csv
	personalInfoCSV := `type,title,first_name,middle_name,last_name,login,date_of_birth,place_of_birth,email,email_type,item_name,phone_number,address,country,state,city,zip,address_recipient,address_building,address_apartment,address_floor,address_door_code,job_title,url
name,MR,John,William,Doe,johndoe,1990-01-15,New York,john@example.com,personal,John Doe,+15551234567,123 Main St,US,CA,Los Angeles,90001,,,,,,,
email,,,,,,,,test@example.com,personal,Test Email,,,,,,,,,,,,,`
	os.WriteFile(filepath.Join(dir, "personalInfo.csv"), []byte(personalInfoCSV), 0644)

	// Create ids.csv
	idsCSV := `type,number,name,issue_date,expiration_date,place_of_issue,state
passport,AB123456,John Doe,2020-01-01,2030-01-01,USA,
license,D1234567,John Doe,2021-06-15,2029-06-15,,CA
social_security,123-45-6789,John Doe,,,,`
	os.WriteFile(filepath.Join(dir, "ids.csv"), []byte(idsCSV), 0644)

	return dir
}

func setupTestZip(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "test.zip")

	zipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("Failed to create zip file: %v", err)
	}
	defer zipFile.Close()

	w := zip.NewWriter(zipFile)

	// Add credentials.csv
	credentialsCSV := `username,username2,username3,title,password,note,url,category,otpUrl
zipuser@example.com,,,Zip Site,zippass,,https://zip.example.com,,`
	f, _ := w.Create("credentials.csv")
	f.Write([]byte(credentialsCSV))

	// Add securenotes.csv
	securenotesCSV := `title,note,category
Zip Note,Note from zip,`
	f, _ = w.Create("securenotes.csv")
	f.Write([]byte(securenotesCSV))

	// Add empty payments.csv (header only)
	paymentsCSV := `type,account_name,account_holder,cc_number,code,expiration_month,expiration_year,routing_number,account_number,country,issuing_bank,note,name`
	f, _ = w.Create("payments.csv")
	f.Write([]byte(paymentsCSV))

	w.Close()

	return zipPath
}

// ---------------------------------------------------------
// HELPER FUNCTION TESTS
// ---------------------------------------------------------

func TestStr(t *testing.T) {
	tests := []struct {
		input    string
		expected *string
	}{
		{"hello", ptr("hello")},
		{"  hello  ", ptr("hello")},
		{"", nil},
		{"   ", nil},
	}

	for _, tt := range tests {
		result := str(tt.input)
		if tt.expected == nil {
			if result != nil {
				t.Errorf("str(%q) = %v, want nil", tt.input, *result)
			}
		} else {
			if result == nil || *result != *tt.expected {
				t.Errorf("str(%q) = %v, want %v", tt.input, result, *tt.expected)
			}
		}
	}
}

func TestStrVal(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"  hello  ", "hello"},
		{"", ""},
		{"   ", ""},
	}

	for _, tt := range tests {
		result := strVal(tt.input)
		if result != tt.expected {
			t.Errorf("strVal(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestResolvePath(t *testing.T) {
	cwd, _ := os.Getwd()

	tests := []struct {
		input    string
		expected string
	}{
		{"/absolute/path", "/absolute/path"},
		{"relative/path", filepath.Join(cwd, "relative/path")},
		{"file.txt", filepath.Join(cwd, "file.txt")},
	}

	for _, tt := range tests {
		result := resolvePath(tt.input)
		if result != tt.expected {
			t.Errorf("resolvePath(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestMakeItem(t *testing.T) {
	folderID := "folder-123"

	t.Run("with name and folder", func(t *testing.T) {
		item := makeItem(ItemTypeLogin, "Test Item", &folderID)
		if item.Name != "Test Item" {
			t.Errorf("Name = %q, want %q", item.Name, "Test Item")
		}
		if item.Type != ItemTypeLogin {
			t.Errorf("Type = %d, want %d", item.Type, ItemTypeLogin)
		}
		if item.FolderID == nil || *item.FolderID != folderID {
			t.Errorf("FolderID = %v, want %v", item.FolderID, folderID)
		}
		if item.ID == "" {
			t.Error("ID should not be empty")
		}
	})

	t.Run("with empty name", func(t *testing.T) {
		item := makeItem(ItemTypeSecureNote, "", nil)
		if item.Name != "Unnamed" {
			t.Errorf("Name = %q, want %q", item.Name, "Unnamed")
		}
	})

	t.Run("with nil folder", func(t *testing.T) {
		item := makeItem(ItemTypeCard, "Card", nil)
		if item.FolderID != nil {
			t.Errorf("FolderID = %v, want nil", item.FolderID)
		}
	})
}

// ---------------------------------------------------------
// CSV PARSING TESTS
// ---------------------------------------------------------

func TestParseCSV_Directory(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	t.Run("existing file", func(t *testing.T) {
		rows, err := parseCSV("credentials.csv")
		if err != nil {
			t.Fatalf("parseCSV failed: %v", err)
		}
		if len(rows) != 3 {
			t.Errorf("got %d rows, want 3", len(rows))
		}
		if rows[0]["username"] != "john@example.com" {
			t.Errorf("first username = %q, want %q", rows[0]["username"], "john@example.com")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		rows, err := parseCSV("nonexistent.csv")
		if err != nil {
			t.Fatalf("parseCSV failed: %v", err)
		}
		if rows != nil {
			t.Errorf("got %v, want nil for missing file", rows)
		}
	})
}

func TestParseCSV_Zip(t *testing.T) {
	zipPath := setupTestZip(t)

	var err error
	zipReader, err = zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("Failed to open zip: %v", err)
	}
	defer func() {
		zipReader.Close()
		zipReader = nil
	}()

	t.Run("existing file in zip", func(t *testing.T) {
		rows, err := parseCSV("credentials.csv")
		if err != nil {
			t.Fatalf("parseCSV failed: %v", err)
		}
		if len(rows) != 1 {
			t.Errorf("got %d rows, want 1", len(rows))
		}
		if rows[0]["username"] != "zipuser@example.com" {
			t.Errorf("username = %q, want %q", rows[0]["username"], "zipuser@example.com")
		}
	})

	t.Run("missing file in zip", func(t *testing.T) {
		rows, err := parseCSV("ids.csv")
		if err != nil {
			t.Fatalf("parseCSV failed: %v", err)
		}
		if rows != nil {
			t.Errorf("got %v, want nil for missing file", rows)
		}
	})
}

// ---------------------------------------------------------
// CONVERTER TESTS
// ---------------------------------------------------------

func TestConvertCredentials(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	folderID := "logins-folder"
	items := convertCredentials(&folderID)

	if len(items) != 3 {
		t.Fatalf("got %d items, want 3", len(items))
	}

	t.Run("basic credential", func(t *testing.T) {
		item := items[0]
		if item.Type != ItemTypeLogin {
			t.Errorf("Type = %d, want %d", item.Type, ItemTypeLogin)
		}
		if item.Name != "Example Site" {
			t.Errorf("Name = %q, want %q", item.Name, "Example Site")
		}
		if item.Login == nil {
			t.Fatal("Login is nil")
		}
		if item.Login.Username == nil || *item.Login.Username != "john@example.com" {
			t.Errorf("Username = %v, want %q", item.Login.Username, "john@example.com")
		}
		if item.Login.Password == nil || *item.Login.Password != "secret123" {
			t.Errorf("Password = %v, want %q", item.Login.Password, "secret123")
		}
		if item.Notes == nil || *item.Notes != "My note" {
			t.Errorf("Notes = %v, want %q", item.Notes, "My note")
		}
		if len(item.Login.URIs) != 1 || item.Login.URIs[0].URI != "https://example.com" {
			t.Errorf("URIs = %v, want single URI https://example.com", item.Login.URIs)
		}
	})

	t.Run("credential with secondary username", func(t *testing.T) {
		item := items[1]
		if len(item.Fields) != 1 {
			t.Fatalf("Fields count = %d, want 1", len(item.Fields))
		}
		if item.Fields[0].Name != "username2" || item.Fields[0].Value != "secondary" {
			t.Errorf("Field = %v, want username2=secondary", item.Fields[0])
		}
	})

	t.Run("credential with TOTP", func(t *testing.T) {
		item := items[1]
		if item.Login.TOTP == nil || *item.Login.TOTP != "otpauth://totp/test" {
			t.Errorf("TOTP = %v, want %q", item.Login.TOTP, "otpauth://totp/test")
		}
	})
}

func TestConvertSecureNotes(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	folderID := "notes-folder"
	items := convertSecureNotes(&folderID)

	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	item := items[0]
	if item.Type != ItemTypeSecureNote {
		t.Errorf("Type = %d, want %d", item.Type, ItemTypeSecureNote)
	}
	if item.Name != "My Secret Note" {
		t.Errorf("Name = %q, want %q", item.Name, "My Secret Note")
	}
	if item.Notes == nil || *item.Notes != "This is a secret note" {
		t.Errorf("Notes = %v, want %q", item.Notes, "This is a secret note")
	}
	if item.SecureNote == nil || item.SecureNote.Type != 0 {
		t.Errorf("SecureNote = %v, want type 0", item.SecureNote)
	}
}

func TestConvertCards(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	folderID := "cards-folder"
	items := convertCards(&folderID)

	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	item := items[0]
	if item.Type != ItemTypeCard {
		t.Errorf("Type = %d, want %d", item.Type, ItemTypeCard)
	}
	if item.Name != "Personal Card" {
		t.Errorf("Name = %q, want %q", item.Name, "Personal Card")
	}
	if item.Card == nil {
		t.Fatal("Card is nil")
	}
	if item.Card.CardholderName == nil || *item.Card.CardholderName != "John Doe" {
		t.Errorf("CardholderName = %v, want %q", item.Card.CardholderName, "John Doe")
	}
	if item.Card.Number == nil || *item.Card.Number != "4111111111111111" {
		t.Errorf("Number = %v, want %q", item.Card.Number, "4111111111111111")
	}
	if item.Card.Code == nil || *item.Card.Code != "123" {
		t.Errorf("Code = %v, want %q", item.Card.Code, "123")
	}
	if item.Card.ExpMonth == nil || *item.Card.ExpMonth != "12" {
		t.Errorf("ExpMonth = %v, want %q", item.Card.ExpMonth, "12")
	}
	if item.Card.ExpYear == nil || *item.Card.ExpYear != "2025" {
		t.Errorf("ExpYear = %v, want %q", item.Card.ExpYear, "2025")
	}
}

func TestConvertBankAccounts(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	folderID := "bank-folder"
	items := convertBankAccounts(&folderID)

	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	item := items[0]
	if item.Type != ItemTypeSecureNote {
		t.Errorf("Type = %d, want %d", item.Type, ItemTypeSecureNote)
	}
	if item.Name != "Checking" {
		t.Errorf("Name = %q, want %q", item.Name, "Checking")
	}
	if len(item.Fields) != 5 {
		t.Fatalf("Fields count = %d, want 5", len(item.Fields))
	}

	// Check routing number is hidden
	var routingField *CustomField
	for i := range item.Fields {
		if item.Fields[i].Name == "Routing Number" {
			routingField = &item.Fields[i]
			break
		}
	}
	if routingField == nil {
		t.Fatal("Routing Number field not found")
	}
	if routingField.Type != CustomFieldTypeHidden {
		t.Errorf("Routing Number type = %d, want %d (hidden)", routingField.Type, CustomFieldTypeHidden)
	}
	if routingField.Value != "021000021" {
		t.Errorf("Routing Number value = %q, want %q", routingField.Value, "021000021")
	}
}

func TestConvertIdentities(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	folderID := "identity-folder"
	items := convertIdentities(&folderID)

	// Should only convert 'name' type rows
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	item := items[0]
	if item.Type != ItemTypeIdentity {
		t.Errorf("Type = %d, want %d", item.Type, ItemTypeIdentity)
	}
	if item.Name != "John Doe" {
		t.Errorf("Name = %q, want %q", item.Name, "John Doe")
	}
	if item.Identity == nil {
		t.Fatal("Identity is nil")
	}
	if item.Identity.FirstName == nil || *item.Identity.FirstName != "John" {
		t.Errorf("FirstName = %v, want %q", item.Identity.FirstName, "John")
	}
	if item.Identity.MiddleName == nil || *item.Identity.MiddleName != "William" {
		t.Errorf("MiddleName = %v, want %q", item.Identity.MiddleName, "William")
	}
	if item.Identity.LastName == nil || *item.Identity.LastName != "Doe" {
		t.Errorf("LastName = %v, want %q", item.Identity.LastName, "Doe")
	}
	if item.Identity.Email == nil || *item.Identity.Email != "john@example.com" {
		t.Errorf("Email = %v, want %q", item.Identity.Email, "john@example.com")
	}
}

func TestConvertIDs(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil

	folderID := "ids-folder"
	items := convertIDs(&folderID)

	if len(items) != 3 {
		t.Fatalf("got %d items, want 3", len(items))
	}

	t.Run("passport", func(t *testing.T) {
		item := items[0]
		if item.Identity == nil {
			t.Fatal("Identity is nil")
		}
		if item.Identity.PassportNumber == nil || *item.Identity.PassportNumber != "AB123456" {
			t.Errorf("PassportNumber = %v, want %q", item.Identity.PassportNumber, "AB123456")
		}
		// Should have issue and expiration date fields
		if len(item.Fields) != 2 {
			t.Errorf("Fields count = %d, want 2", len(item.Fields))
		}
	})

	t.Run("license", func(t *testing.T) {
		item := items[1]
		if item.Identity.LicenseNumber == nil || *item.Identity.LicenseNumber != "D1234567" {
			t.Errorf("LicenseNumber = %v, want %q", item.Identity.LicenseNumber, "D1234567")
		}
		if item.Identity.State == nil || *item.Identity.State != "CA" {
			t.Errorf("State = %v, want %q", item.Identity.State, "CA")
		}
	})

	t.Run("social security", func(t *testing.T) {
		item := items[2]
		if item.Identity.SSN == nil || *item.Identity.SSN != "123-45-6789" {
			t.Errorf("SSN = %v, want %q", item.Identity.SSN, "123-45-6789")
		}
	})
}

// ---------------------------------------------------------
// INTEGRATION TESTS
// ---------------------------------------------------------

func TestFullConversion_Directory(t *testing.T) {
	dir := setupTestDir(t)
	inputPath = dir
	zipReader = nil
	outputPath = filepath.Join(t.TempDir(), "output.json")

	// Run conversion (simulating main logic)
	folderID := "test-folder"
	var items []Item
	items = append(items, convertCredentials(&folderID)...)
	items = append(items, convertCards(&folderID)...)
	items = append(items, convertBankAccounts(&folderID)...)
	items = append(items, convertIdentities(&folderID)...)
	items = append(items, convertIDs(&folderID)...)
	items = append(items, convertSecureNotes(&folderID)...)

	export := BitwardenExport{
		Encrypted: false,
		Folders:   []Folder{{ID: folderID, Name: "Test"}},
		Items:     items,
	}

	jsonData, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	err = os.WriteFile(outputPath, jsonData, 0644)
	if err != nil {
		t.Fatalf("Write file failed: %v", err)
	}

	// Verify output
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Read file failed: %v", err)
	}

	var result BitwardenExport
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if result.Encrypted != false {
		t.Error("Encrypted should be false")
	}

	// Count by type
	counts := make(map[ItemType]int)
	for _, item := range result.Items {
		counts[item.Type]++
	}

	if counts[ItemTypeLogin] != 3 {
		t.Errorf("Logins = %d, want 3", counts[ItemTypeLogin])
	}
	if counts[ItemTypeCard] != 1 {
		t.Errorf("Cards = %d, want 1", counts[ItemTypeCard])
	}
	if counts[ItemTypeSecureNote] != 3 { // 2 notes + 1 bank account
		t.Errorf("SecureNotes = %d, want 3", counts[ItemTypeSecureNote])
	}
	if counts[ItemTypeIdentity] != 4 { // 1 personal info + 3 IDs
		t.Errorf("Identities = %d, want 4", counts[ItemTypeIdentity])
	}
}

func TestFullConversion_Zip(t *testing.T) {
	zipPath := setupTestZip(t)

	var err error
	zipReader, err = zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("Failed to open zip: %v", err)
	}
	defer func() {
		zipReader.Close()
		zipReader = nil
	}()

	folderID := "test-folder"
	var items []Item
	items = append(items, convertCredentials(&folderID)...)
	items = append(items, convertSecureNotes(&folderID)...)

	if len(items) != 2 { // 1 credential + 1 note
		t.Errorf("Total items = %d, want 2", len(items))
	}
}

// ---------------------------------------------------------
// EDGE CASE TESTS
// ---------------------------------------------------------

func TestEmptyCSV(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	// Create empty CSV (header only)
	emptyCSV := `title,note,category`
	os.WriteFile(filepath.Join(dir, "securenotes.csv"), []byte(emptyCSV), 0644)

	items := convertSecureNotes(nil)
	if len(items) != 0 {
		t.Errorf("got %d items, want 0 for empty CSV", len(items))
	}
}

func TestMissingFields(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	// CSV with minimal data
	minimalCSV := `username,title,password,url
,,,`
	os.WriteFile(filepath.Join(dir, "credentials.csv"), []byte(minimalCSV), 0644)

	items := convertCredentials(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	// Should use fallback name
	if items[0].Name != "Login" {
		t.Errorf("Name = %q, want %q", items[0].Name, "Login")
	}
}

func TestSecureNotesFallbackName(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `title,note,category
,Some note content,`
	os.WriteFile(filepath.Join(dir, "securenotes.csv"), []byte(csv), 0644)

	items := convertSecureNotes(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].Name != "Secure Note" {
		t.Errorf("Name = %q, want %q", items[0].Name, "Secure Note")
	}
}

func TestCardsFallbackNames(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	// Test various fallback scenarios
	csv := `type,account_name,account_holder,cc_number,code,expiration_month,expiration_year,routing_number,account_number,country,issuing_bank,note,name
payment_card,Account Name Only,John,4111111111111111,123,12,2025,,,US,VISA,,
payment_card,,John,4222222222222222,456,01,2026,,,US,MC,,`
	os.WriteFile(filepath.Join(dir, "payments.csv"), []byte(csv), 0644)

	items := convertCards(nil)
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	// First card uses account_name as fallback
	if items[0].Name != "Account Name Only" {
		t.Errorf("First card Name = %q, want %q", items[0].Name, "Account Name Only")
	}

	// Second card uses "Card" as final fallback
	if items[1].Name != "Card" {
		t.Errorf("Second card Name = %q, want %q", items[1].Name, "Card")
	}
}

func TestBankAccountsFallbackName(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `type,account_name,account_holder,cc_number,code,expiration_month,expiration_year,routing_number,account_number,country,issuing_bank,note,name
bank,,John Doe,,,,,021000021,123456789,US,Chase,This is a note,`
	os.WriteFile(filepath.Join(dir, "payments.csv"), []byte(csv), 0644)

	items := convertBankAccounts(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	if items[0].Name != "Bank Account" {
		t.Errorf("Name = %q, want %q", items[0].Name, "Bank Account")
	}

	// Test that note is set
	if items[0].Notes == nil || *items[0].Notes != "This is a note" {
		t.Errorf("Notes = %v, want %q", items[0].Notes, "This is a note")
	}
}

func TestIdentitiesFallbackNames(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `type,title,first_name,middle_name,last_name,login,date_of_birth,place_of_birth,email,email_type,item_name,phone_number,address,country,state,city,zip,address_recipient,address_building,address_apartment,address_floor,address_door_code,job_title,url
name,,,,,,,,,,,,,,,,,,,,,,,
name,,,,,,,,,,Item Name,,,,,,,,,,,,,`
	os.WriteFile(filepath.Join(dir, "personalInfo.csv"), []byte(csv), 0644)

	items := convertIdentities(nil)
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	// First identity uses "Identity" fallback
	if items[0].Name != "Identity" {
		t.Errorf("First identity Name = %q, want %q", items[0].Name, "Identity")
	}

	// Second identity uses item_name
	if items[1].Name != "Item Name" {
		t.Errorf("Second identity Name = %q, want %q", items[1].Name, "Item Name")
	}
}

func TestIDsFallbackName(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `type,number,name,issue_date,expiration_date,place_of_issue,state
passport,XY999,,,,USA,`
	os.WriteFile(filepath.Join(dir, "ids.csv"), []byte(csv), 0644)

	items := convertIDs(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	// Should use "type - number" format
	if items[0].Name != "passport - XY999" {
		t.Errorf("Name = %q, want %q", items[0].Name, "passport - XY999")
	}
}

func TestIDsWithoutDates(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `type,number,name,issue_date,expiration_date,place_of_issue,state
license,D999,No Dates,,,CA,NY`
	os.WriteFile(filepath.Join(dir, "ids.csv"), []byte(csv), 0644)

	items := convertIDs(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	// Should have no date fields
	if len(items[0].Fields) != 0 {
		t.Errorf("Fields count = %d, want 0", len(items[0].Fields))
	}
}

func TestCredentialsWithURL(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	// Test URL as fallback name
	csv := `username,username2,username3,title,password,note,url,category,otpUrl
user@test.com,,,,pass123,,https://fallback-url.com,,`
	os.WriteFile(filepath.Join(dir, "credentials.csv"), []byte(csv), 0644)

	items := convertCredentials(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	// Should use URL as name when title is empty
	if items[0].Name != "https://fallback-url.com" {
		t.Errorf("Name = %q, want %q", items[0].Name, "https://fallback-url.com")
	}
}

func TestCredentialsWithUsername3(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `username,username2,username3,title,password,note,url,category,otpUrl
main@test.com,second,third,Multi User,pass,,https://test.com,,`
	os.WriteFile(filepath.Join(dir, "credentials.csv"), []byte(csv), 0644)

	items := convertCredentials(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	if len(items[0].Fields) != 2 {
		t.Fatalf("Fields count = %d, want 2", len(items[0].Fields))
	}

	// Check username3 field exists
	hasUsername3 := false
	for _, f := range items[0].Fields {
		if f.Name == "username3" && f.Value == "third" {
			hasUsername3 = true
		}
	}
	if !hasUsername3 {
		t.Error("username3 field not found")
	}
}

func TestCredentialsNoURI(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	csv := `username,username2,username3,title,password,note,url,category,otpUrl
user@test.com,,,No URL,pass123,,,, `
	os.WriteFile(filepath.Join(dir, "credentials.csv"), []byte(csv), 0644)

	items := convertCredentials(nil)
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	if len(items[0].Login.URIs) != 0 {
		t.Errorf("URIs count = %d, want 0", len(items[0].Login.URIs))
	}
}

func TestParseCSV_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	// Completely empty file
	os.WriteFile(filepath.Join(dir, "empty.csv"), []byte(""), 0644)

	rows, err := parseCSV("empty.csv")
	if err != nil {
		t.Fatalf("parseCSV failed: %v", err)
	}
	if rows != nil {
		t.Errorf("got %v, want nil for empty file", rows)
	}
}

func TestMissingCSVFiles(t *testing.T) {
	dir := t.TempDir()
	inputPath = dir
	zipReader = nil

	// Test all converters with missing files
	t.Run("missing credentials", func(t *testing.T) {
		items := convertCredentials(nil)
		if items != nil {
			t.Errorf("got %v, want nil", items)
		}
	})

	t.Run("missing securenotes", func(t *testing.T) {
		items := convertSecureNotes(nil)
		if items != nil {
			t.Errorf("got %v, want nil", items)
		}
	})

	t.Run("missing payments", func(t *testing.T) {
		cards := convertCards(nil)
		if cards != nil {
			t.Errorf("cards: got %v, want nil", cards)
		}
		banks := convertBankAccounts(nil)
		if banks != nil {
			t.Errorf("banks: got %v, want nil", banks)
		}
	})

	t.Run("missing personalInfo", func(t *testing.T) {
		items := convertIdentities(nil)
		if items != nil {
			t.Errorf("got %v, want nil", items)
		}
	})

	t.Run("missing ids", func(t *testing.T) {
		items := convertIDs(nil)
		if items != nil {
			t.Errorf("got %v, want nil", items)
		}
	})
}

func TestZipWithNestedPath(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "nested.zip")

	zipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("Failed to create zip file: %v", err)
	}

	w := zip.NewWriter(zipFile)
	// Create file in nested directory
	f, _ := w.Create("export/data/credentials.csv")
	f.Write([]byte(`username,username2,username3,title,password,note,url,category,otpUrl
nested@test.com,,,Nested,pass,,https://nested.com,,`))
	w.Close()
	zipFile.Close()

	zipReader, err = zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("Failed to open zip: %v", err)
	}
	defer func() {
		zipReader.Close()
		zipReader = nil
	}()

	rows, err := parseCSV("credentials.csv")
	if err != nil {
		t.Fatalf("parseCSV failed: %v", err)
	}
	if len(rows) != 1 {
		t.Errorf("got %d rows, want 1", len(rows))
	}
	if rows[0]["username"] != "nested@test.com" {
		t.Errorf("username = %q, want %q", rows[0]["username"], "nested@test.com")
	}
}

// ---------------------------------------------------------
// HELPERS
// ---------------------------------------------------------

func ptr(s string) *string {
	return &s
}
