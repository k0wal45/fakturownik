// Typy zgodne z JSON-em backendu (backend/internal/model, internal/api).

export const VAT_RATES = [
  "23",
  "22",
  "8",
  "7",
  "5",
  "4",
  "3",
  "0 KR",
  "0 WDT",
  "0 EX",
  "zw",
  "oo",
  "np I",
  "np II",
] as const;
export type VatRate = (typeof VAT_RATES)[number];

export const BUYER_ID_TYPES = ["PL_NIP", "EU_VAT", "OTHER_ID", "NONE"] as const;
export type BuyerIdType = (typeof BUYER_ID_TYPES)[number];

export const EXEMPTION_KINDS = ["LAW", "DIRECTIVE", "OTHER"] as const;
export type ExemptionKind = (typeof EXEMPTION_KINDS)[number];

export type VatStatus = "ACTIVE_VAT" | "EXEMPT";
export type SaleDateMode = "SINGLE_DATE" | "PERIOD";
export type InvoiceStatus = "DRAFT" | "XML_GENERATED" | "KSEF_NUMBER_ADDED" | "PDF_GENERATED";

export type Seller = {
  nip: string;
  name: string;
  countryCode: string;
  addressL1: string;
  addressL2: string;
  email: string;
  phone: string;
  vatStatus: VatStatus;
  iban: string;
  swift: string;
  bankName: string;
};

export type Buyer = {
  idType: BuyerIdType;
  nip: string;
  kodUE: string;
  nrVatUE: string;
  idCountry: string;
  nrId: string;
  name: string;
  countryCode: string;
  addressL1: string;
  addressL2: string;
  email: string;
  phone: string;
  jst: boolean;
  gv: boolean;
};

export type Contractor = Buyer & { id: number };

export type Item = {
  name: string;
  unit: string;
  quantity: string;
  unitPrice: string;
  vatRate: VatRate;
  gtu: string;
  pkwiu: string;
  cn: string;
};

export type Invoice = {
  scenario: string;
  outsideKsef: boolean;
  invoiceType: string;
  number: string;
  issueDate: string;
  issuePlace: string;
  saleDateMode: SaleDateMode;
  saleDate: string;
  periodFrom: string;
  periodTo: string;
  currency: string;
  buyer: Buyer;
  items: Item[];
  notes: { key: string; value: string }[];
  annotations: {
    cashMethod: boolean;
    selfBilling: boolean;
    reverseCharge: boolean;
    splitPayment: boolean;
    triangular: boolean;
    exemption: { kind: ExemptionKind | ""; text: string };
  };
  payment: {
    dueDate: string;
    method: string;
    iban: string;
    swift: string;
    bankName: string;
    paid: boolean;
    paidDate: string;
  };
  exchangeRate: { mode: "NBP" | "MANUAL"; rate: string };
  showPlnConversion: boolean; // false wyłącza przeliczenie w każdej wersji PDF
  plnConversion: Partial<PlnConversion>; // czego nie wybrano, jest jak ostatnio dla tego kontrahenta
};

export type Label = { pl: string; en: string };
type Option = { code: string; label: Label; enabled: boolean };
export type Country = { code: string; label: Label };

export type Scenario = {
  code: string;
  label: Label;
  buyerIdType: BuyerIdType;
  vatRates: VatRate[];
  currency: string;
  saleDateMode: SaleDateMode;
  unit: string;
  reverseCharge: boolean;
};

export type Dictionaries = {
  scenarios: Scenario[];
  vatRates: { code: VatRate; percent: number; label: Label; hidden: boolean }[];
  paymentMethods: Option[];
  invoiceTypes: Option[];
  currencies: string[];
  units: string[];
  exemptionBases: string[];
  gtu: string[];
  countries: Country[];
  euVatPrefixes: Country[];
  pdfLanguages: Country[];
  ksef: {
    env: "test" | "demo" | "prod";
    appUrl: string;
    onlyFrom: string; // od tej daty wystawienia KSeF jest obowiązkowy
  };
};

export type Totals = {
  lineNet: string[];
  groups: { rate: VatRate; net: string; vat: string; gross: string; vatPln?: string }[];
  net: string;
  vat: string;
  gross: string;
  vatPln?: string;
  netPln?: string;
};

/** Które wersje PDF mają kurs i przeliczenie: w języku nabywcy i osobna polska. */
export type PlnConversion = { main: boolean; polish: boolean };

export type Rate = { rate: string; table?: string; date?: string; provisional?: boolean };

/** Dzień, przed którym szukamy tabeli NBP, i skąd się wziął. */
export type RateReference = { date: string; kind: "SALE" | "ISSUE" | "WDT_ISSUE" | "WDT_LIMIT" };

export type Preview = {
  totals: Totals | null;
  rate: Rate | null;
  rateReference: RateReference | null; // null dla kursu ręcznego
  plnConversion?: PlnConversion; // co zaznaczyć, dopóki użytkownik sam nie wybierze
  fields: Record<string, string>;
  warnings: string[];
};

/** Podsumowanie miesiąca. Kwoty są tekstem, np. "1920.00". */
export type MonthSummary = {
  month: string;
  invoices: {
    id: number;
    number: string;
    buyer: string;
    saleDate: string;
    currency: string;
    net: string;
    rate: string; // pusty dla PLN i gdy kursu nie ma
    netPln: string | null; // null, gdy brakuje kursu
  }[];
  revenue: string;
  missingRates: number;
  vatUe: { country: string; number: string; kind: "SERVICES" | "GOODS"; triangular: boolean; total: string }[];
  vatUeDeadline: string;
  vatUeMissing: number;
  costs: { category: string; total: string }[];
  costsTotal: string;
  income: string;
  sellerPaysVat: boolean;
};

export type BackupCounts = { invoices: number; costs: number; contractors: number };

export type BackupList = {
  items: { name: string; kind: "auto" | "przed-przywroceniem"; size: number; createdAt: string }[];
  keep: number; // 0 = kopie dzienne wyłączone
  maxUpload: number; // bajty
};

/** Sprawdzona kopia, która czeka na potwierdzenie. */
export type BackupPreview = {
  token: string;
  createdAt: string;
  appVersion: string;
  schemaVersion: number;
  ksefEnv: string;
  otherKsefEnv: boolean;
  counts: BackupCounts;
  current: BackupCounts; // dane, które zostaną zastąpione
};

export type InvoiceSummary = {
  id: number;
  status: InvoiceStatus;
  outsideKsef: boolean;
  number: string;
  issueDate: string;
  buyerName: string;
  currency: string;
  gross: string;
  ksefNumber: string;
};

export type InvoiceView = InvoiceSummary & {
  invoice: Invoice;
  seller: Seller | null;
  totals: Totals | null;
  rate: Rate | null;
  grossPln: string; // pusta dla PLN, bez kursu i w wersji roboczej
  plnConversion: PlnConversion; // które wersje PDF mają domyślnie przeliczenie na złote
  hash: string;
  qrUrl: string; // pusty bez numeru KSeF
  hasKsefXml: boolean;
  hasUpo: boolean;
  files: { lang: string; createdAt: string; url: string }[];
  createdAt: string;
  updatedAt: string;
  warnings: string[];
};

export type PdfRequest = {
  languages: string[];
  bilingual: boolean;
  includePolish: boolean;
  plnConversion: string[]; // nazwy plików z przeliczeniem, np. "en-pl"
  outsideConfirmed: boolean; // „Rozumiem” przy fakturze poza KSeF od 2027 r.
};

export type ViesResult = { valid: boolean; name: string; address: string };
