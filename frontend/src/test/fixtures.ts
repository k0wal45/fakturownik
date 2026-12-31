import type { Dictionaries, Invoice, InvoiceView, Preview, Seller } from "../types";

const label = (s: string) => ({ pl: s, en: `${s} (en)` });

/** Skrócone słowniki o takim samym kształcie jak w backendzie. */
export const dict: Dictionaries = {
  scenarios: [
    {
      code: "EU_SERVICES_REVERSE_CHARGE",
      label: label("Usługi dla firmy z UE"),
      buyerIdType: "EU_VAT",
      vatRates: ["np II"],
      currency: "EUR",
      saleDateMode: "PERIOD",
      unit: "dzień",
      reverseCharge: true,
    },
    {
      code: "DOMESTIC_VAT",
      label: label("Faktura krajowa z VAT"),
      buyerIdType: "PL_NIP",
      vatRates: ["23", "8", "5", "0 KR", "zw"],
      currency: "PLN",
      saleDateMode: "SINGLE_DATE",
      unit: "szt.",
      reverseCharge: false,
    },
    {
      code: "DOMESTIC_EXEMPT",
      label: label("Sprzedawca zwolniony"),
      buyerIdType: "PL_NIP",
      vatRates: ["zw"],
      currency: "PLN",
      saleDateMode: "SINGLE_DATE",
      unit: "usł.",
      reverseCharge: false,
    },
  ],
  vatRates: [
    { code: "23", percent: 23, label: label("23%"), hidden: false },
    { code: "22", percent: 22, label: label("22%"), hidden: true },
    { code: "zw", percent: 0, label: label("zw."), hidden: false },
    { code: "np II", percent: 0, label: label("np II"), hidden: false },
  ],
  paymentMethods: [{ code: "6", label: label("przelew"), enabled: true }],
  invoiceTypes: [
    { code: "VAT", label: label("podstawowa"), enabled: true },
    { code: "KOR", label: label("korygująca"), enabled: false },
  ],
  currencies: ["PLN", "EUR"],
  units: ["szt.", "dzień"],
  exemptionBases: ["art. 113 ust. 1 ustawy o VAT"],
  gtu: ["GTU_12"],
  countries: [
    { code: "PL", label: label("Polska") },
    { code: "CZ", label: label("Czechy") },
    { code: "US", label: label("Stany Zjednoczone") },
  ],
  euVatPrefixes: [
    { code: "CZ", label: label("Czechy") },
    { code: "PL", label: label("Polska") },
  ],
  pdfLanguages: [
    { code: "en", label: label("angielski") },
    { code: "pl", label: label("polski") },
    { code: "cs", label: label("czeski") },
  ],
  ksef: { env: "test", appUrl: "https://ap-test.ksef.mf.gov.pl", onlyFrom: "2027-01-01" },
};

export const seller: Seller = {
  nip: "5265877635",
  name: "Testowa Firma",
  countryCode: "PL",
  addressL1: "ul. Prosta 1",
  addressL2: "",
  email: "",
  phone: "",
  vatStatus: "EXEMPT",
  iban: "PL61109010140000071219812874",
  swift: "",
  bankName: "",
};

export const preview: Preview = {
  totals: {
    lineNet: ["1920.00"],
    groups: [{ rate: "np II", net: "1920.00", vat: "0.00", gross: "1920.00" }],
    net: "1920.00",
    vat: "0.00",
    gross: "1920.00",
    netPln: "8220.48",
  },
  rate: { rate: "4.2815", table: "242/A/NBP/2026", date: "2026-12-14" },
  rateReference: { date: "2026-12-15", kind: "SALE" },
  plnConversion: { main: true, polish: true },
  fields: {},
  warnings: ["Przykładowe ostrzeżenie"],
};

export const KSEF_NUMBER = "5265877635-20261215-0100001AF629-3B";

/** Faktura z gotowym XML. */
export const xmlView = {
  id: 7,
  status: "XML_GENERATED",
  outsideKsef: false,
  number: "1/12/2026",
  issueDate: "2026-12-15",
  buyerName: "Example s.r.o.",
  currency: "EUR",
  gross: "1920.00",
  ksefNumber: "",
  invoice: { saleDateMode: "SINGLE_DATE", showPlnConversion: true, buyer: { idType: "EU_VAT" } },
  seller,
  totals: preview.totals,
  rate: preview.rate,
  grossPln: "8220.48",
  plnConversion: { main: true, polish: true },
  hash: "abc",
  qrUrl: "",
  hasKsefXml: false,
  hasUpo: false,
  files: [],
  createdAt: "",
  updatedAt: "",
  warnings: [],
} as unknown as InvoiceView;

/** Ta sama faktura po wpisaniu numeru KSeF. */
export const savedView: InvoiceView = {
  ...xmlView,
  status: "KSEF_NUMBER_ADDED",
  ksefNumber: KSEF_NUMBER,
  qrUrl: "https://qr-test.ksef.mf.gov.pl/invoice/x",
  hasUpo: true,
};

export type Call = { method: string; url: string; body: Invoice; form?: FormData };

/** Podstawia backend. Odpowiedzią może być też Promise. Zwraca listę wykonanych żądań. */
export function fakeBackend(routes: Record<string, unknown>): Call[] {
  const calls: Call[] = [];
  const all: Record<string, unknown> = {
    "GET /api/dictionaries": dict,
    "GET /api/seller": seller,
    "GET /api/contractors": [],
    "GET /api/invoices": [],
    "GET /api/invoices/next-number": { number: "3/12/2026" },
    "POST /api/invoices/preview": preview,
    ...routes,
  };
  globalThis.fetch = (async (url: string, init: RequestInit) => {
    const method = init.method ?? "GET";
    const form = init.body instanceof FormData ? init.body : undefined;
    const json = init.body && !form && !(init.body instanceof Blob);
    const body = (json ? JSON.parse(init.body as string) : undefined) as Invoice;
    calls.push({ method, url, body, form });
    const answer = await all[`${method} ${url.split("?")[0]}`];
    if (answer === undefined) return new Response("{}", { status: 404 });
    const { status = 200, body: content = answer } = (answer as { status?: number; body?: unknown }) ?? {};
    return new Response(JSON.stringify(typeof status === "number" ? content : answer), {
      status: typeof status === "number" ? status : 200,
    });
  }) as typeof fetch;
  return calls;
}
