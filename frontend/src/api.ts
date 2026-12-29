import type { Lang } from "./i18n";
import type {
  BackupList,
  BackupPreview,
  Buyer,
  Contractor,
  Dictionaries,
  Invoice,
  InvoiceSummary,
  InvoiceView,
  MonthSummary,
  PdfRequest,
  Preview,
  Seller,
  ViesResult,
} from "./types";
import { translate } from "./i18n";

export type Cost = {
  id: number;
  date: string; // RRRR-MM-DD
  description: string;
  category: string;
  amount: number; // grosze
};

export type CostList = {
  month: string;
  items: Cost[];
  total: number; // grosze
  categories: string[];
};

export type FieldErrors = Record<string, string>;

type ErrorBody = { code: string; message: string; fields?: FieldErrors; details?: string[] };

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: FieldErrors = {},
    public details: string[] = [],
  ) {
    super(message);
  }
}

let lang: Lang = "pl";

/** Język komunikatów z backendu (nagłówek Accept-Language). */
export function setApiLang(next: Lang) {
  lang = next;
}

async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { "Accept-Language": lang };
  const form = body instanceof FormData; // nagłówek z granicą multipart ustawia przeglądarka
  const file = body instanceof Blob; // kopia zapasowa; Windows podaje dla ZIP różne typy
  if (file) headers["Content-Type"] = "application/zip";
  else if (body !== undefined && !form) headers["Content-Type"] = "application/json";
  const res = await fetch(url, {
    method,
    credentials: "same-origin",
    headers,
    body: body === undefined || form || file ? body : JSON.stringify(body),
  }).catch((cause: unknown) => {
    throw new Error(translate(lang, "error.network"), { cause });
  });
  if (!res.ok) throw await toApiError(res);
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

async function toApiError(res: Response): Promise<ApiError> {
  try {
    const { error } = (await res.json()) as { error: ErrorBody };
    return new ApiError(res.status, error.code, error.message, error.fields, error.details);
  } catch {
    return new ApiError(res.status, "http", translate(lang, "error.http", { status: res.status }));
  }
}

export const api = {
  login: (password: string) => request<void>("POST", "/api/login", { password }),
  logout: () => request<void>("POST", "/api/logout"),
  costs: (month: string) => request<CostList>("GET", `/api/costs?month=${encodeURIComponent(month)}`),
  createCost: (c: Omit<Cost, "id">) => request<Cost>("POST", "/api/costs", c),
  deleteCost: (id: number) => request<void>("DELETE", `/api/costs/${id}`),

  summary: (month: string) => request<MonthSummary>("GET", `/api/summary?${new URLSearchParams({ month })}`),

  backups: () => request<BackupList>("GET", "/api/backup"),
  inspectBackup: (file: File) => request<BackupPreview>("POST", "/api/backup/inspect", file),
  restoreBackup: (token: string) => request<{ saved: string }>("POST", "/api/backup/restore", { token }),

  dictionaries: () => request<Dictionaries>("GET", "/api/dictionaries"),
  seller: () => request<Seller | null>("GET", "/api/seller"),
  saveSeller: (s: Seller) => request<Seller>("PUT", "/api/seller", s),
  contractors: () => request<Contractor[]>("GET", "/api/contractors"),
  createContractor: (b: Buyer) => request<Contractor>("POST", "/api/contractors", b),
  updateContractor: (id: number, b: Buyer) => request<Contractor>("PUT", `/api/contractors/${id}`, b),
  deleteContractor: (id: number) => request<void>("DELETE", `/api/contractors/${id}`),
  vies: (country: string, number: string) =>
    request<ViesResult>("GET", `/api/vies?${new URLSearchParams({ country, number })}`),

  invoices: () => request<InvoiceSummary[]>("GET", "/api/invoices"),
  invoice: (id: number) => request<InvoiceView>("GET", `/api/invoices/${id}`),
  nextNumber: (date: string) =>
    request<{ number: string }>("GET", `/api/invoices/next-number?${new URLSearchParams({ date })}`),
  previewInvoice: (inv: Invoice, id = 0) =>
    request<Preview>("POST", `/api/invoices/preview${id ? `?id=${id}` : ""}`, inv),
  saveInvoice: (inv: Invoice, id = 0, draft = false) =>
    request<InvoiceView>(id ? "PUT" : "POST", `/api/invoices${id ? `/${id}` : ""}${draft ? "?draft=true" : ""}`, inv),
  deleteInvoice: (id: number) => request<void>("DELETE", `/api/invoices/${id}`),
  addKsef: (id: number, form: FormData) => request<InvoiceView>("POST", `/api/invoices/${id}/ksef`, form),
  duplicateInvoice: (id: number) => request<InvoiceView>("POST", `/api/invoices/${id}/duplicate`),
  createPdf: (id: number, req: PdfRequest) => request<InvoiceView>("POST", `/api/invoices/${id}/pdf`, req),
  removeKsef: (id: number) => request<InvoiceView>("DELETE", `/api/invoices/${id}/ksef`),
};
