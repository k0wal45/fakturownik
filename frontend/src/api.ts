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

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    credentials: "same-origin",
    headers: body !== undefined ? { "Content-Type": "application/json" } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  if (!res.ok) {
    let msg = `Błąd ${res.status}`;
    try {
      const data = await res.json();
      if (data?.error) msg = data.error;
    } catch {
      /* odpowiedź bez JSON */
    }
    throw new ApiError(res.status, msg);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const api = {
  login: (password: string) => request<void>("POST", "/api/login", { password }),
  logout: () => request<void>("POST", "/api/logout"),
  list: (month: string) => request<CostList>("GET", `/api/costs?month=${encodeURIComponent(month)}`),
  create: (c: Omit<Cost, "id">) => request<Cost>("POST", "/api/costs", c),
  remove: (id: number) => request<void>("DELETE", `/api/costs/${id}`),
};
