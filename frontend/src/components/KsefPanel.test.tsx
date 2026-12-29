import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import App from "../App";
import { isKsefNumber } from "../lib/checks";
import { fakeBackend, preview, seller } from "../test/fixtures";
import type { InvoiceView } from "../types";

const NUMBER = "5265877635-20261215-0100001AF629-3B";

const view = {
  id: 7,
  status: "XML_GENERATED",
  outsideKsef: false,
  number: "1/12/2026",
  issueDate: "2026-12-15",
  buyerName: "Example s.r.o.",
  currency: "EUR",
  gross: "1920.00",
  ksefNumber: "",
  invoice: { saleDateMode: "NONE" },
  seller,
  totals: preview.totals,
  rate: null,
  hash: "abc",
  qrUrl: "",
  hasKsefXml: false,
  hasUpo: false,
  files: [],
  createdAt: "",
  updatedAt: "",
  warnings: [],
} as unknown as InvoiceView;

const saved: InvoiceView = {
  ...view,
  status: "KSEF_NUMBER_ADDED",
  ksefNumber: NUMBER,
  qrUrl: "https://qr-test.ksef.mf.gov.pl/invoice/x",
  hasUpo: true,
};

beforeEach(() => {
  location.hash = "#/invoices/7";
});

async function openDialog(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole("button", { name: "Wpisz numer KSeF" }));
  return within(screen.getByRole("dialog"));
}

test("suma kontrolna numeru KSeF", () => {
  // numery z dokumentacji MF
  for (const n of ["5265877635-20250826-0100001AF629-AF", "5265877635-20250709-0100E01D6840-3C"]) {
    expect(isKsefNumber(n)).toBe(true);
  }
  for (const n of ["", "5265877635-20250826-0100001AF628-AF", "5265877635-20250826-0100001AF629-AE"]) {
    expect(isKsefNumber(n)).toBe(false);
  }
});

test("instrukcja prowadzi do właściwej Aplikacji Podatnika", async () => {
  fakeBackend({ "GET /api/invoices/7": view });
  render(<App />);
  expect(await screen.findByRole("link", { name: "ap-test.ksef.mf.gov.pl" })).toHaveAttribute(
    "href",
    "https://ap-test.ksef.mf.gov.pl",
  );
  expect(screen.getByText(/Środowisko testowe/)).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Pobierz XML" })).toHaveAttribute("href", "/api/invoices/7/xml");
});

test("literówka w numerze nie trafia do backendu, poprawny numer zapisuje się", async () => {
  const calls = fakeBackend({ "GET /api/invoices/7": view, "POST /api/invoices/7/ksef": saved });
  const user = userEvent.setup();
  render(<App />);
  const dialog = await openDialog(user);
  const posts = () => calls.filter((c) => c.method === "POST");

  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(dialog.getByLabelText("Numer KSeF")).toHaveAccessibleDescription("Wpisz numer KSeF albo wgraj UPO.");
  await user.type(dialog.getByLabelText("Numer KSeF"), NUMBER.replace("F629", "F628"));
  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(dialog.getByLabelText("Numer KSeF")).toBeInvalid();
  expect(posts()).toHaveLength(0);

  await user.clear(dialog.getByLabelText("Numer KSeF"));
  await user.type(dialog.getByLabelText("Numer KSeF"), ` ${NUMBER.toLowerCase()} `);
  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(await screen.findByRole("link", { name: "Sprawdź fakturę w KSeF" })).toHaveAttribute("href", saved.qrUrl);
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  expect(screen.queryByRole("link", { name: "Edytuj" })).not.toBeInTheDocument();
  expect([...posts()[0].form!.entries()]).toEqual([["ksefNumber", NUMBER]]);
});

test("samo UPO wystarcza, a błąd backendu zostaje w oknie", async () => {
  const error = { code: "hash_mismatch", message: "W KSeF jest inny plik", details: ["szczegół"] };
  const calls = fakeBackend({
    "GET /api/invoices/7": view,
    "POST /api/invoices/7/ksef": { status: 409, body: { error } },
  });
  const user = userEvent.setup();
  render(<App />);
  const dialog = await openDialog(user);
  await user.upload(dialog.getByLabelText("UPO (plik XML)"), new File(["<a/>"], "upo.xml", { type: "text/xml" }));
  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(await dialog.findByRole("alert")).toHaveTextContent("W KSeF jest inny plik");
  expect(dialog.getByRole("alert")).toHaveTextContent("szczegół");
  expect(calls.find((c) => c.method === "POST")!.form!.get("upo")).toBeInstanceOf(File);
  await user.click(dialog.getByRole("button", { name: "Anuluj" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

test("usunięcie numeru wymaga potwierdzenia", async () => {
  const calls = fakeBackend({ "GET /api/invoices/7": saved, "DELETE /api/invoices/7/ksef": view });
  const user = userEvent.setup();
  const confirm = vi.spyOn(window, "confirm").mockReturnValue(false);
  render(<App />);
  await user.click(await screen.findByRole("button", { name: "Usuń numer" }));
  expect(calls.some((c) => c.method === "DELETE")).toBe(false);
  confirm.mockReturnValue(true);
  await user.click(screen.getByRole("button", { name: "Usuń numer" }));
  await waitFor(() => expect(screen.getByRole("button", { name: "Wpisz numer KSeF" })).toBeInTheDocument());
});
