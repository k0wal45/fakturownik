import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import App from "../../App";
import { fakeBackend, preview, xmlView } from "../../test/fixtures";

beforeEach(() => {
  location.hash = "#/invoices/new";
});
afterEach(() => void vi.restoreAllMocks());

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

test("po błędnym wysłaniu fokus trafia na pierwsze błędne pole", async () => {
  fakeBackend({});
  // w przeglądarce klatka bywa wcześniejsza niż setTimeout(0), którym fokus ustawiałby react-hook-form
  vi.spyOn(window, "requestAnimationFrame").mockImplementation((run) => Number(setTimeout(() => run(0), 0)));
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  await screen.findByText("Popraw zaznaczone pola i spróbuj ponownie.");
  await new Promise((done) => setTimeout(done, 50)); // dłużej niż wszystkie zaplanowane zmiany fokusu
  expect(screen.getByLabelText("Prefiks kraju")).toHaveFocus();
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

test("wpisywanie roku w dacie wystawienia nie psuje terminu płatności", async () => {
  const calls = fakeBackend({});
  render(<App />);
  await scenario();
  const issued = screen.getByLabelText("Data wystawienia");
  const due = screen.getByLabelText("Termin płatności");
  fireEvent.change(issued, { target: { value: "2026-12-29" } });
  fireEvent.change(due, { target: { value: "2027-01-12" } });
  // tyle zdarzeń wysyła przeglądarka, gdy użytkownik wpisuje „2027”
  for (const value of ["0002-12-29", "0020-12-29", "0202-12-29", "2027-12-29"])
    fireEvent.change(issued, { target: { value } });
  expect(due).toHaveValue("2028-01-12");
  await waitFor(() => expect(calls.some((c) => c.url.endsWith("date=2027-12-29"))).toBe(true));
  expect(calls.some((c) => c.url.includes("date=0"))).toBe(false);
});

test("podwójne kliknięcie zapisuje jedną wersję roboczą", async () => {
  const calls = fakeBackend({ "POST /api/invoices": new Promise(() => {}) });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await user.dblClick(screen.getByRole("button", { name: "Zapisz wersję roboczą" }));
  expect(calls.filter((c) => c.url === "/api/invoices?draft=true")).toHaveLength(1);
  expect(screen.getByRole("button", { name: "Zapisz wersję roboczą" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Generuj XML" })).toBeDisabled();
});

test("po nieudanym zapisie wersji roboczej można spróbować ponownie", async () => {
  fakeBackend({
    "POST /api/invoices": { status: 500, body: { error: { code: "internal", message: "Błąd serwera." } } },
  });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await user.click(screen.getByRole("button", { name: "Zapisz wersję roboczą" }));
  expect(await screen.findByText("Błąd serwera.")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Zapisz wersję roboczą" })).toBeEnabled();
});

test("ostrzeżenia z wystawienia widać na stronie faktury", async () => {
  const warnings = ["Tych znaków nie da się pokazać na PDF, zastąpi je □: 软"];
  fakeBackend({
    "POST /api/invoices": { status: 201, body: { ...xmlView, warnings } },
    "GET /api/invoices/7": xmlView,
  });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await fillBuyerAndItem(user);
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  expect(await screen.findByRole("heading", { name: "Faktura 1/12/2026" })).toBeInTheDocument();
  expect(screen.getByText(warnings[0])).toBeInTheDocument();
});

test("gdy NBP nie działa, kurs można wpisać ręcznie", async () => {
  const message = "NBP nie odpowiada. Wpisz kurs ręcznie.";
  const calls = fakeBackend({
    "POST /api/invoices": {
      status: 422,
      body: { error: { code: "validation_failed", message: "Popraw pola.", fields: { "exchangeRate.rate": message } } },
    },
  });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await fillBuyerAndItem(user);
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  const rate = await screen.findByLabelText("Kurs EUR w złotych");
  expect(rate).toHaveAccessibleDescription(message);
  expect(screen.getByLabelText("Kurs waluty")).toHaveValue("NBP"); // samo ponowienie znów pyta NBP
  await user.type(rate, "4,28");
  expect(screen.getByLabelText("Kurs EUR w złotych")).toHaveValue("4,28");
  expect(screen.getByLabelText("Kurs waluty")).toHaveValue("MANUAL");
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  const sent = () => calls.filter((c) => c.method === "POST" && c.url === "/api/invoices");
  await waitFor(() => expect(sent()).toHaveLength(2));
  expect(sent()[1].body.exchangeRate).toEqual({ mode: "MANUAL", rate: "4.28" });
});

test("brak kursu z NBP widać już w trakcie wypełniania", async () => {
  const message = "Nie udało się pobrać kursu z NBP.";
  fakeBackend({
    "POST /api/invoices/preview": { body: { ...preview, rate: null, fields: { "exchangeRate.rate": message } } },
  });
  render(<App />);
  await scenario();
  expect(await screen.findByLabelText("Kurs EUR w złotych")).toHaveAccessibleDescription(message);
});

test("pod kursem widać, od której daty jest liczony", async () => {
  const rate = { rate: "4.4313", table: "252/A/NBP/2026", date: "2026-12-30", provisional: false };
  const body = (kind: string, provisional = false) => ({
    ...preview,
    rate: { ...rate, provisional },
    rateReference: { date: "2026-12-31", kind },
  });
  const responses = { "POST /api/invoices/preview": { body: body("SALE") } };
  fakeBackend(responses);
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await waitFor(() =>
    expect(screen.getByLabelText("Kurs waluty")).toHaveAccessibleDescription(
      "Kurs 4,4313 z 30.12.2026, tabela 252/A/NBP/2026. Liczy się ostatni dzień roboczy przed datą wykonania (31.12.2026).",
    ),
  );
  responses["POST /api/invoices/preview"].body = body("WDT_ISSUE", true);
  fakeBackend(responses);
  await user.type(screen.getByLabelText("Nazwa nabywcy"), "x");
  await waitFor(() =>
    expect(screen.getByLabelText("Kurs waluty")).toHaveAccessibleDescription(
      /przed datą wystawienia \(31\.12\.2026\): przy WDT .* Kurs tymczasowy/,
    ),
  );
});

test("faktura poza KSeF od 2027 r. pokazuje ostrzeżenie", async () => {
  fakeBackend({});
  const user = userEvent.setup();
  render(<App />);
  const date = await screen.findByLabelText(/Data wystawienia/);
  fireEvent.change(date, { target: { value: "2027-01-01" } });
  expect(screen.queryByText(/faktury trzeba wystawiać w KSeF/)).not.toBeInTheDocument();
  await user.click(screen.getByLabelText(/Faktura poza KSeF/));
  expect(screen.getByRole("alert")).toHaveTextContent("Od 01.01.2027 faktury trzeba wystawiać w KSeF.");
  fireEvent.change(date, { target: { value: "2026-12-31" } });
  expect(screen.queryByText(/faktury trzeba wystawiać w KSeF/)).not.toBeInTheDocument();
});

test("zmiana typu nabywcy odznacza procedurę trójstronną", async () => {
  const calls = fakeBackend({ "POST /api/invoices": { status: 201, body: { id: 8 } } });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  await user.click(screen.getByLabelText(/procedura trójstronna/));
  await user.selectOptions(screen.getByLabelText("Identyfikator nabywcy"), "PL_NIP");
  await user.click(screen.getByRole("button", { name: "Zapisz wersję roboczą" }));
  await waitFor(() => expect(location.hash).toBe("#/invoices"));
  expect(calls.find((c) => c.url === "/api/invoices?draft=true")!.body.annotations.triangular).toBe(false);
});

test("kurs można pokazać tylko na wybranej wersji PDF", async () => {
  const calls = fakeBackend({
    // serwer podpowiada wybór zapamiętany dla kontrahenta
    "POST /api/invoices/preview": { body: { ...preview, plnConversion: { main: false, polish: true } } },
    "POST /api/invoices": { status: 201, body: { id: 7 } },
  });
  const user = userEvent.setup();
  render(<App />);
  await scenario();
  const foreign = () => screen.getByLabelText("Kurs i przeliczenie na złote na PDF w języku obcym");
  const polish = () => screen.getByLabelText("Kurs i przeliczenie na złote na polskim PDF");
  await waitFor(() => expect(foreign()).not.toBeChecked());
  expect(polish()).toBeChecked();
  await user.click(foreign());
  await user.click(polish());
  expect(foreign()).toBeChecked();
  expect(polish()).not.toBeChecked();
  await fillBuyerAndItem(user);
  await user.click(screen.getByRole("button", { name: "Generuj XML" }));
  await waitFor(() => expect(location.hash).toBe("#/invoices/7"));
  const sent = calls.find((c) => c.method === "POST" && c.url === "/api/invoices")!.body;
  expect(sent.plnConversion).toEqual({ main: true, polish: false });

  // faktura w złotych nie ma czego przeliczać
  location.hash = "#/invoices/new";
  await user.selectOptions(await scenario(), "DOMESTIC_EXEMPT");
  expect(screen.queryByLabelText(/przeliczenie na złote/)).not.toBeInTheDocument();
});

test("podpowiedź dla poprzedniej waluty nie zmienia wyboru wersji PDF", async () => {
  // podgląd faktury w złotych: bez przeliczenia
  const responses = {
    "POST /api/invoices/preview": { body: { ...preview, plnConversion: { main: false, polish: false } } } as unknown,
    "POST /api/invoices": { status: 201, body: { id: 8 } },
  };
  const calls = fakeBackend(responses);
  const user = userEvent.setup();
  render(<App />);
  await user.selectOptions(await scenario(), "DOMESTIC_EXEMPT");
  await screen.findByText("Przykładowe ostrzeżenie");
  responses["POST /api/invoices/preview"] = new Promise(() => {}); // NBP długo nie odpowiada
  const later = fakeBackend(responses);
  await user.selectOptions(screen.getByLabelText("Waluta"), "EUR");
  expect(screen.getByLabelText(/na PDF w języku obcym/)).toBeChecked();
  await user.click(screen.getByLabelText(/na polskim PDF/));
  await user.click(screen.getByRole("button", { name: "Zapisz wersję roboczą" }));
  await waitFor(() => expect(location.hash).toBe("#/invoices"));
  const sent = [...calls, ...later].find((c) => c.url === "/api/invoices?draft=true")!.body;
  // drugie pole nie jest utrwalone, więc zależy od kontrahenta
  expect(sent.plnConversion).toEqual({ polish: false });
});

test("inny kontrahent nie przejmuje wyboru wersji PDF z kursem", async () => {
  const contractor = (id: number, nrVatUE: string) => ({
    ...{ id, idType: "EU_VAT", nip: "", kodUE: "CZ", nrVatUE, idCountry: "", nrId: "", name: `Klient ${id}` },
    ...{ countryCode: "CZ", addressL1: "Dlouhá 1", addressL2: "", email: "", phone: "", jst: false, gv: false },
  });
  const calls = fakeBackend({
    "GET /api/contractors": [contractor(1, "11111111"), contractor(2, "22222222")],
    "POST /api/invoices": { status: 201, body: { id: 8 } },
  });
  const user = userEvent.setup();
  render(<App />);
  const saved = await screen.findByLabelText(/Zapisany kontrahent/);
  await user.selectOptions(saved, "1");
  await user.click(screen.getByLabelText(/na PDF w języku obcym/));
  expect(screen.getByLabelText(/na PDF w języku obcym/)).not.toBeChecked();
  await user.selectOptions(saved, "2");
  expect(screen.getByLabelText(/na PDF w języku obcym/)).toBeChecked();
  await user.click(screen.getByRole("button", { name: "Zapisz wersję roboczą" }));
  await waitFor(() => expect(location.hash).toBe("#/invoices"));
  expect(calls.find((c) => c.url === "/api/invoices?draft=true")!.body.plnConversion).toEqual({});
});
