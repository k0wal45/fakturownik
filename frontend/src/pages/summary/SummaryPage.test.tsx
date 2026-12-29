import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../../App";
import { todayISO } from "../../lib/dates";
import { fakeBackend } from "../../test/fixtures";
import type { MonthSummary } from "../../types";

const report: MonthSummary = {
  month: todayISO().slice(0, 7),
  invoices: [
    {
      id: 7,
      number: "1/12/2026",
      buyer: "Example s.r.o.",
      saleDate: "2026-12-15",
      currency: "EUR",
      net: "1920.00",
      rate: "4.2815",
      netPln: "8220.48",
    },
    {
      id: 8,
      number: "2/12/2026",
      buyer: "Beta",
      saleDate: "2026-12-16",
      currency: "EUR",
      net: "10.00",
      rate: "",
      netPln: null,
    },
  ],
  revenue: "8220.48",
  missingRates: 1,
  vatUe: [{ country: "CZ", number: "12345678", kind: "SERVICES", triangular: false, total: "8220" }],
  vatUeDeadline: "2027-01-25",
  vatUeMissing: 1,
  costs: [{ category: "Biuro", total: "120.50" }],
  costsTotal: "120.50",
  income: "8099.98",
  sellerPaysVat: false,
};

beforeEach(() => {
  location.hash = "#/summary";
});

const section = (name: RegExp) => screen.getByRole("heading", { name, level: 2 }).closest("section")!;

test("podsumowanie pokazuje przychód, VAT-UE, koszty i dochód", async () => {
  fakeBackend({ "GET /api/summary": report });
  const user = userEvent.setup();
  render(<App />);
  expect(await screen.findByRole("link", { name: "1/12/2026" })).toHaveAttribute("href", "#/invoices/7");
  expect(section(/Przychód/)).toHaveTextContent(/8\s?220,48\s?PLN/);
  expect(within(section(/Przychód/)).getByText("4,2815")).toBeInTheDocument();
  expect(within(section(/Przychód/)).getByText("brak kursu")).toBeInTheDocument();
  expect(section(/Przychód/)).toHaveTextContent("Faktury bez zapisanego kursu: 1.");
  expect(section(/VAT-UE/)).toHaveTextContent("Termin złożenia: 25.01.2027");
  expect(section(/Koszty/)).toHaveTextContent(/120,50\s?PLN/);
  expect(section(/Dochód/)).toHaveTextContent(/8\s?099,98\s?PLN/);
  expect(section(/Dochód/)).toHaveTextContent("Dochód orientacyjny – bez korekt i składek ZUS");
  expect(screen.queryByText(/Jesteś czynnym podatnikiem VAT/)).not.toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Pobierz CSV" })).toHaveAttribute(
    "href",
    `/api/summary/csv?month=${report.month}&lang=pl`,
  );

  await user.click(screen.getByRole("button", { name: "Kopiuj wiersz CZ12345678" }));
  expect(await screen.findByText("Skopiowano.")).toBeInTheDocument();
  expect(await navigator.clipboard.readText()).toBe("CZ\t12345678\t8220");
});

test("zmiana miesiąca pobiera nowe dane i nie pokazuje starych", async () => {
  const calls = fakeBackend({ "GET /api/summary": report });
  const user = userEvent.setup();
  render(<App />);
  await screen.findByRole("link", { name: "1/12/2026" });
  await user.click(screen.getByRole("button", { name: "Poprzedni miesiąc" }));
  await waitFor(() => expect(calls.filter((c) => c.url.startsWith("/api/summary"))).toHaveLength(2));
  expect(calls.at(-1)!.url).not.toContain(report.month);
  // odpowiedź dotyczy innego miesiąca niż wybrany
  expect(screen.queryByRole("link", { name: "1/12/2026" })).not.toBeInTheDocument();
});
