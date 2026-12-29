import type { Lang } from "./i18n";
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
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(url, {
    method,
    credentials: "same-origin",
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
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
};
