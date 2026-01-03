import fs from 'fs';
import path from 'path';
import Papa from 'papaparse';
import { randomUUID } from 'crypto';

const INPUT_DIR = path.join(__dirname, '..', '1-input');
const OUTPUT_DIR = path.join(__dirname, '..', '2-output');

// ---------------------------------------------------------
// BITWARDEN TYPES
// ---------------------------------------------------------

interface BitwardenExport {
  encrypted: boolean;
  folders: Folder[];
  items: Item[];
}

interface Folder {
  id: string;
  name: string;
}

interface Item {
  id: string;
  organizationId: string | null;
  folderId: string | null;
  type: ItemType;
  name: string;
  notes: string | null;
  favorite: boolean;
  login?: LoginData;
  secureNote?: SecureNoteData;
  card?: CardData;
  identity?: IdentityData;
  fields?: CustomField[];
  reprompt: number;
}

enum ItemType {
  Login = 1,
  SecureNote = 2,
  Card = 3,
  Identity = 4
}

interface LoginData {
  username: string | null;
  password: string | null;
  totp: string | null;
  uris: { match: null; uri: string }[];
}

interface CardData {
  cardholderName: string | null;
  brand: string | null;
  number: string | null;
  expMonth: string | null;
  expYear: string | null;
  code: string | null;
}

interface IdentityData {
  title: string | null;
  firstName: string | null;
  middleName: string | null;
  lastName: string | null;
  address1: string | null;
  address2: string | null;
  city: string | null;
  state: string | null;
  postalCode: string | null;
  country: string | null;
  company: string | null;
  email: string | null;
  phone: string | null;
  ssn: string | null;
  username: string | null;
  passportNumber: string | null;
  licenseNumber: string | null;
}

interface SecureNoteData {
  type: 0;
}

interface CustomField {
  name: string;
  value: string;
  type: CustomFieldType;
  linkedId: string | null;
}

enum CustomFieldType {
  Text = 0,
  Hidden = 1,
}

// ---------------------------------------------------------
// HELPERS
// ---------------------------------------------------------

const parseCSV = <T>(fileName: string): T[] => {
  const filePath = path.join(INPUT_DIR, fileName);
  if (!fs.existsSync(filePath)) {
    console.log(`Skipping ${fileName} (not found in ${INPUT_DIR})`);
    return [];
  }
  const raw = fs.readFileSync(filePath, 'utf-8');
  const result = Papa.parse<T>(raw, { header: true, skipEmptyLines: true });
  return result.data;
};

const str = (val: string | undefined): string | null => val?.trim() || null;

const makeItem = (type: ItemType, name: string, folderId: string | null = null): Item => ({
  id: randomUUID(),
  organizationId: null,
  folderId,
  type,
  name: name || 'Unnamed',
  notes: null,
  favorite: false,
  reprompt: 0,
});

// ---------------------------------------------------------
// CONVERTERS
// ---------------------------------------------------------

// credentials.csv -> Login items
const convertCredentials = (folderId: string | null): Item[] => {
  interface CredentialRow {
    username: string;
    username2: string;
    username3: string;
    title: string;
    password: string;
    note: string;
    url: string;
    category: string;
    otpUrl: string;
  }

  const rows = parseCSV<CredentialRow>('credentials.csv');
  return rows.map(row => {
    const item = makeItem(ItemType.Login, row.title || row.url || 'Login', folderId);
    item.notes = str(row.note);
    item.login = {
      username: str(row.username),
      password: str(row.password),
      totp: str(row.otpUrl),
      uris: row.url ? [{ match: null, uri: row.url }] : [],
    };

    // Add extra usernames as custom fields
    const fields: CustomField[] = [];
    if (row.username2) fields.push({ name: 'username2', value: row.username2, type: CustomFieldType.Text, linkedId: null });
    if (row.username3) fields.push({ name: 'username3', value: row.username3, type: CustomFieldType.Text, linkedId: null });
    if (fields.length) item.fields = fields;

    return item;
  });
};

// securenotes.csv -> SecureNote items
const convertSecureNotes = (folderId: string | null): Item[] => {
  interface SecureNoteRow {
    title: string;
    note: string;
    category: string;
  }

  const rows = parseCSV<SecureNoteRow>('securenotes.csv');
  return rows.map(row => {
    const item = makeItem(ItemType.SecureNote, row.title || 'Secure Note', folderId);
    item.notes = str(row.note);
    item.secureNote = { type: 0 };
    return item;
  });
};

// payments.csv (payment_card) -> Card items
const convertCards = (folderId: string | null): Item[] => {
  interface PaymentRow {
    type: string;
    account_name: string;
    account_holder: string;
    cc_number: string;
    code: string;
    expiration_month: string;
    expiration_year: string;
    routing_number: string;
    account_number: string;
    country: string;
    issuing_bank: string;
    note: string;
    name: string;
  }

  const rows = parseCSV<PaymentRow>('payments.csv');
  return rows
    .filter(row => row.type === 'payment_card')
    .map(row => {
      const item = makeItem(ItemType.Card, row.name || row.account_name || 'Card', folderId);
      item.notes = str(row.note);
      item.card = {
        cardholderName: str(row.account_holder),
        brand: str(row.issuing_bank),
        number: str(row.cc_number),
        expMonth: str(row.expiration_month),
        expYear: str(row.expiration_year),
        code: str(row.code),
      };
      return item;
    });
};

// payments.csv (bank) -> SecureNote items
const convertBankAccounts = (folderId: string | null): Item[] => {
  interface PaymentRow {
    type: string;
    account_name: string;
    account_holder: string;
    routing_number: string;
    account_number: string;
    country: string;
    issuing_bank: string;
    note: string;
  }

  const rows = parseCSV<PaymentRow>('payments.csv');
  return rows
    .filter(row => row.type === 'bank')
    .map(row => {
      const item = makeItem(ItemType.SecureNote, row.account_name || 'Bank Account', folderId);
      item.secureNote = { type: 0 };
      item.fields = [
        { name: 'Account Holder', value: row.account_holder || '', type: CustomFieldType.Text, linkedId: null },
        { name: 'Routing Number', value: row.routing_number || '', type: CustomFieldType.Hidden, linkedId: null },
        { name: 'Account Number', value: row.account_number || '', type: CustomFieldType.Hidden, linkedId: null },
        { name: 'Bank', value: row.issuing_bank || '', type: CustomFieldType.Text, linkedId: null },
        { name: 'Country', value: row.country || '', type: CustomFieldType.Text, linkedId: null },
      ];
      if (row.note) item.notes = row.note;
      return item;
    });
};

// personalInfo.csv -> Identity items (only 'name' type rows have identity data)
const convertIdentities = (folderId: string | null): Item[] => {
  interface PersonalInfoRow {
    type: string;
    title: string;
    first_name: string;
    middle_name: string;
    last_name: string;
    login: string;
    date_of_birth: string;
    place_of_birth: string;
    email: string;
    email_type: string;
    item_name: string;
    phone_number: string;
    address: string;
    country: string;
    state: string;
    city: string;
    zip: string;
  }

  const rows = parseCSV<PersonalInfoRow>('personalInfo.csv');

  return rows
    .filter(row => row.type === 'name')
    .map(row => {
      const name = [row.first_name, row.last_name].filter(Boolean).join(' ') || row.item_name || 'Identity';
      const item = makeItem(ItemType.Identity, name, folderId);
      item.identity = {
        title: str(row.title),
        firstName: str(row.first_name),
        middleName: str(row.middle_name),
        lastName: str(row.last_name),
        address1: str(row.address),
        address2: null,
        city: str(row.city),
        state: str(row.state),
        postalCode: str(row.zip),
        country: str(row.country),
        company: null,
        email: str(row.email),
        phone: str(row.phone_number),
        ssn: null,
        username: str(row.login),
        passportNumber: null,
        licenseNumber: null,
      };
      return item;
    });
};

// ids.csv -> Identity items with passport/license/SSN
const convertIDs = (folderId: string | null): Item[] => {
  interface IDRow {
    type: string;
    number: string;
    name: string;
    issue_date: string;
    expiration_date: string;
    place_of_issue: string;
    state: string;
  }

  const rows = parseCSV<IDRow>('ids.csv');

  return rows.map(row => {
    const itemName = row.name || `${row.type} - ${row.number}`;
    const item = makeItem(ItemType.Identity, itemName, folderId);

    item.identity = {
      title: null,
      firstName: null,
      middleName: null,
      lastName: null,
      address1: null,
      address2: null,
      city: null,
      state: str(row.state),
      postalCode: null,
      country: str(row.place_of_issue),
      company: null,
      email: null,
      phone: null,
      ssn: row.type === 'social_security' ? str(row.number) : null,
      username: null,
      passportNumber: row.type === 'passport' ? str(row.number) : null,
      licenseNumber: row.type === 'license' ? str(row.number) : null,
    };

    // Add expiration as custom field
    const fields: CustomField[] = [];
    if (row.issue_date) fields.push({ name: 'Issue Date', value: row.issue_date, type: CustomFieldType.Text, linkedId: null });
    if (row.expiration_date) fields.push({ name: 'Expiration Date', value: row.expiration_date, type: CustomFieldType.Text, linkedId: null });
    if (fields.length) item.fields = fields;

    return item;
  });
};

// ---------------------------------------------------------
// MAIN
// ---------------------------------------------------------

const folders: Folder[] = [
  { id: randomUUID(), name: 'Logins' },
  { id: randomUUID(), name: 'Cards' },
  { id: randomUUID(), name: 'Bank Accounts' },
  { id: randomUUID(), name: 'Identities' },
  { id: randomUUID(), name: 'IDs' },
  { id: randomUUID(), name: 'Secure Notes' },
];

const folderMap: Record<string, string> = Object.fromEntries(folders.map(f => [f.name, f.id]));

const items: Item[] = [
  ...convertCredentials(folderMap['Logins'] ?? null),
  ...convertCards(folderMap['Cards'] ?? null),
  ...convertBankAccounts(folderMap['Bank Accounts'] ?? null),
  ...convertIdentities(folderMap['Identities'] ?? null),
  ...convertIDs(folderMap['IDs'] ?? null),
  ...convertSecureNotes(folderMap['Secure Notes'] ?? null),
];

const exportData: BitwardenExport = {
  encrypted: false,
  folders,
  items,
};

const outputPath = path.join(OUTPUT_DIR, 'bitwarden_export.json');
fs.writeFileSync(outputPath, JSON.stringify(exportData, null, 2));
console.log(`✅ Created ${outputPath}`);
console.log(`   - Logins: ${items.filter(i => i.type === ItemType.Login).length}`);
console.log(`   - Cards: ${items.filter(i => i.type === ItemType.Card).length}`);
console.log(`   - Identities: ${items.filter(i => i.type === ItemType.Identity).length}`);
console.log(`   - Secure Notes: ${items.filter(i => i.type === ItemType.SecureNote).length}`);
