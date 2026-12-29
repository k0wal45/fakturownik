import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../App";
import { fakeBackend } from "../test/fixtures";

beforeEach(() => {
  location.hash = "#/invoices/new";
});

const scenario = () => screen.findByLabelText("Scenariusz");

async function fillBuyerAndItem(user: ReturnType<typeof userEvent.setup>) {
  await user.selectOptions(await screen.findByLabelText("Prefiks kraju"), "CZ");
  await user.type(screen.getByLabelText("Numer VAT UE"), "12345678");
  await user.type(screen.getByLabelText("Nazwa nabywcy"), "Example s.r.o.");
  await user.type(screen.getByLabelText("Adres, linia 1"), "Dlouhá 1");
  await user.type(screen.getByLabelText("Nazwa towaru lub usługi"), "Services");
  await user.clear(screen.getByLabelText("Ilość"));
  await user.type(screen.getByLabelText("Ilość"), "24");
  await user.type(screen.getByLabelText("Cena netto"), "80,00");
}

test("przełączanie scenariusza pokazuje i ukrywa właściwe pola", async () => {
  fakeBackend({});
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  // domyślnie: usługi dla firmy z UE
  expect(screen.getByLabelText("Numer VAT UE")).toBeInTheDocument();
  expect(screen.getByLabelText("Okres od")).toBeInTheDocument();
  expect(screen.getByLabelText("Kurs waluty")).toBeInTheDocument();
  expect(screen.getByLabelText(/odwrotne obciążenie/)).toBeChecked();
  expect(screen.getByLabelText(/odwrotne obciążenie/)).toBeDisabled();
  expect(screen.queryByLabelText("Przepis")).not.toBeInTheDocument();

  await user.selectOptions(await scenario(), "DOMESTIC_EXEMPT");
  expect(screen.getByLabelText("NIP nabywcy")).toBeInTheDocument();
  expect(screen.queryByLabelText("Numer VAT UE")).not.toBeInTheDocument();
  expect(screen.queryByLabelText("Kurs waluty")).not.toBeInTheDocument();
  expect(screen.getByLabelText("Data dostawy lub wykonania usługi")).toBeInTheDocument();
  expect(screen.getByLabelText("Przepis")).toHaveValue("art. 113 ust. 1 ustawy o VAT");
  expect(screen.getByLabelText(/odwrotne obciążenie/)).not.toBeChecked();
});

test("niepełny formularz pokazuje błędy i nie wysyła faktury", async () => {
  const calls = fakeBackend({});
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  expect(await screen.findByText("Popraw zaznaczone pola i spróbuj ponownie.")).toBeInTheDocument();
  expect(screen.getByLabelText("Nazwa nabywcy")).toBeInvalid();
  expect(screen.getByLabelText("Cena netto")).toBeInvalid();
  expect(calls.some((c) => c.method === "POST" && c.url === "/api/invoices")).toBe(false);
  // poprawienie pola usuwa jego błąd
  await user.type(screen.getByLabelText("Nazwa nabywcy"), "Example");
  await waitFor(() => expect(screen.getByLabelText("Nazwa nabywcy")).toBeValid());
});

test("poprawna faktura jest wysyłana i otwiera się jej strona", async () => {
  const saved = { id: 7, status: "XML_GENERATED", number: "3/12/2026" };
  const calls = fakeBackend({ "POST /api/invoices": { status: 201, body: saved } });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  expect(screen.getByLabelText("Numer faktury")).toHaveValue("3/12/2026");
  await fillBuyerAndItem(user);
  const summary = screen.getByRole("heading", { name: "Podsumowanie" }).closest("section")!;
  expect(await within(summary).findByText("Przykładowe ostrzeżenie")).toBeInTheDocument();
  expect(summary).toHaveTextContent(/1\s?920,00\s?EUR/);
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  await waitFor(() => expect(location.hash).toBe("#/invoices/7"));
  const sent = calls.find((c) => c.method === "POST" && c.url === "/api/invoices")!.body;
  expect(sent.items).toEqual([
    {
      name: "Services",
      unit: "dzień",
      quantity: "24",
      unitPrice: "80.00",
      vatRate: "np II",
      gtu: "",
      pkwiu: "",
      cn: "",
    },
  ]);
  expect(sent.buyer).toMatchObject({ idType: "EU_VAT", kodUE: "CZ", nrVatUE: "12345678", countryCode: "CZ" });
  expect(sent.payment.iban).toBe("PL61109010140000071219812874");
});

test("błędy z backendu trafiają do pól", async () => {
  fakeBackend({
    "POST /api/invoices": {
      status: 422,
      body: {
        error: {
          code: "validation_failed",
          message: "Popraw zaznaczone pola.",
          fields: { number: "Faktura z tym numerem już istnieje." },
        },
      },
    },
  });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await fillBuyerAndItem(user);
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  await waitFor(() => expect(screen.getByLabelText("Numer faktury")).toBeInvalid());
  expect(screen.getByLabelText("Numer faktury")).toHaveAccessibleDescription("Faktura z tym numerem już istnieje.");
});

test("wersja robocza zapisuje się mimo braków", async () => {
  const calls = fakeBackend({ "POST /api/invoices": { status: 201, body: { id: 8 } } });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await user.click(screen.getByRole("button", { name: "Zapisz wersję roboczą" }));
  await waitFor(() => expect(location.hash).toBe("#/invoices"));
  expect(calls.some((c) => c.url === "/api/invoices?draft=true")).toBe(true);
});
