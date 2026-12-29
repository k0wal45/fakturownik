import type { InvoiceStatus, InvoiceSummary } from "../../types";

/** Pusty tekst oznacza brak filtru. */
export type Filters = { query: string; status: InvoiceStatus | ""; month: string };
export const NO_FILTERS: Filters = { query: "", status: "", month: "" };

/** "2026-12-31" → "2026-12"; wersja robocza może nie mieć daty. */
const monthOf = (v: InvoiceSummary) => v.issueDate.slice(0, 7);

/** Miesiące, w których są faktury, w kolejności listy (od najnowszego). */
export const monthsOf = (invoices: InvoiceSummary[]) => [...new Set(invoices.map(monthOf))].filter(Boolean);

/** Faktury pasujące do wyszukiwania i miesiąca. Status jest osobno, bo kafelki liczą faktury w każdym statusie. */
export function filterInvoices(invoices: InvoiceSummary[], { query, month }: Filters) {
  const wanted = query.trim().toLowerCase();
  return invoices.filter(
    (v) =>
      (!month || monthOf(v) === month) &&
      [v.number, v.buyerName, v.ksefNumber].some((text) => text.toLowerCase().includes(wanted)),
  );
}

export const withStatus = (invoices: InvoiceSummary[], status: Filters["status"]) =>
  status ? invoices.filter((v) => v.status === status) : invoices;
