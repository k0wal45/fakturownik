import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../../App";
import { fakeBackend, KSEF_NUMBER, savedView, xmlView } from "../../test/fixtures";

const list = [
  { ...savedView, id: 3, number: "1/01/2027", issueDate: "2027-01-10", buyerName: "Alfa GmbH" },
  { ...xmlView, id: 2, number: "2/12/2026", issueDate: "2026-12-20", buyerName: "Beta s.r.o." },
  { ...xmlView, id: 1, status: "DRAFT", number: "", issueDate: "", buyerName: "Gamma", gross: "" },
];

beforeEach(() => {
  location.hash = "#/invoices";
});

const shown = () => screen.getAllByRole("rowheader").map((cell) => cell.textContent);

test("filtry historii zawężają listę", async () => {
  fakeBackend({ "GET /api/invoices": list });
  const user = userEvent.setup();
  render(<App />);
  const statuses = within(await screen.findByRole("group", { name: "Status" }));
  const status = (name: string) => statuses.getByRole("button", { name });
  expect(shown()).toEqual(["1/01/2027", "2/12/2026", "(bez numeru)"]);

  await user.click(status("1 XML gotowy"));
  expect(status("1 XML gotowy")).toHaveAttribute("aria-pressed", "true");
  expect(shown()).toEqual(["2/12/2026"]);
  await user.click(status("3 Wszystkie"));
  await user.selectOptions(screen.getByLabelText("Miesiąc"), "01.2027");
  expect(shown()).toEqual(["1/01/2027"]);
  expect(status("1 Wszystkie")).toBeInTheDocument(); // liczby uwzględniają miesiąc
  await user.selectOptions(screen.getByLabelText("Miesiąc"), "");

  const search = screen.getByLabelText(/Szukaj/);
  await user.type(search, "beta");
  expect(shown()).toEqual(["2/12/2026"]);
  await user.clear(search);
  await user.type(search, KSEF_NUMBER.slice(-15));
  expect(shown()).toEqual(["1/01/2027"]);
  await user.type(search, "xyz");
  expect(screen.getByText("Brak faktur pasujących do filtrów.")).toBeInTheDocument();
});

test("długa lista dzieli się na strony, a filtr wraca na pierwszą", async () => {
  const many = Array.from({ length: 60 }, (_, i) => ({ ...xmlView, id: i + 1, number: `${60 - i}/12/2026` }));
  many[59] = { ...many[59], buyerName: "Omega" };
  fakeBackend({ "GET /api/invoices": many });
  const user = userEvent.setup();
  render(<App />);
  const pages = within(await screen.findByRole("navigation", { name: "Strony listy" }));
  const button = (name: string) => pages.getByRole("button", { name });
  expect(shown()).toHaveLength(25);
  expect(screen.getByText("Pokazano 1–25 z 60")).toBeInTheDocument();
  expect(button("Poprzednia strona")).toHaveAttribute("aria-disabled", "true");

  await user.click(button("Strona 3"));
  expect(button("Strona 3")).toHaveAttribute("aria-current", "page");
  expect(shown()).toHaveLength(10);
  expect(screen.getByText("Pokazano 51–60 z 60")).toBeInTheDocument();
  await user.click(button("Następna strona")); // na ostatniej stronie nic nie robi
  expect(shown()).toHaveLength(10);

  // szukanie obejmuje całą listę, nie tylko widoczną stronę
  await user.click(button("Strona 1"));
  await user.click(button("Następna strona"));
  const search = screen.getByLabelText(/Szukaj/);
  await user.type(search, "omega");
  expect(shown()).toEqual(["1/12/2026"]);
  expect(screen.queryByRole("navigation", { name: "Strony listy" })).not.toBeInTheDocument();
  await user.clear(search);
  expect(shown()[0]).toBe("60/12/2026");
});

test("lista podpowiada następny krok", async () => {
  const outside = { ...xmlView, id: 4, number: "4/12/2026", outsideKsef: true };
  const done = { ...savedView, id: 5, number: "5/12/2026", status: "PDF_GENERATED" };
  fakeBackend({ "GET /api/invoices": [...list, outside, done] });
  render(<App />);
  const next = async (name: RegExp) => within(await screen.findByRole("row", { name })).queryAllByRole("link")[1];
  expect(await next(/Gamma/)).toHaveAttribute("href", "#/invoices/1/edit");
  expect(await next(/Gamma/)).toHaveTextContent("Dokończ fakturę");
  expect(await next(/^2\/12/)).toHaveTextContent("Wpisz numer KSeF");
  expect(await next(/^1\/01/)).toHaveTextContent("Utwórz PDF");
  expect(await next(/^4\/12.*XML gotowy, poza KSeF/)).toHaveTextContent("Utwórz PDF");
  expect(await next(/^5\/12/)).toBeUndefined();
});

test("„Wystaw podobną” otwiera nową wersję roboczą", async () => {
  const calls = fakeBackend({
    "GET /api/invoices": list,
    "POST /api/invoices/3/duplicate": { ...xmlView, id: 9, status: "DRAFT" },
  });
  const user = userEvent.setup();
  render(<App />);
  await user.click((await screen.findAllByRole("button", { name: "Wystaw podobną" }))[0]);
  await waitFor(() => expect(location.hash).toBe("#/invoices/9/edit"));
  expect(calls.some((c) => c.url === "/api/invoices/3/duplicate")).toBe(true);
});

test("okres z formularza znika, gdy obowiązuje inny plik z KSeF", async () => {
  const invoice = { ...savedView.invoice, saleDateMode: "PERIOD", periodFrom: "2026-11-23", periodTo: "2026-12-15" };
  const routes = { "GET /api/invoices/7": { ...savedView, invoice } };
  fakeBackend(routes);
  location.hash = "#/invoices/7";
  const { unmount } = render(<App />);
  expect(await screen.findByText("Okres")).toBeInTheDocument();
  unmount();
  fakeBackend({ "GET /api/invoices/7": { ...savedView, invoice, hasKsefXml: true } });
  render(<App />);
  expect(await screen.findByRole("heading", { name: "Faktura 1/12/2026" })).toBeInTheDocument();
  expect(screen.queryByText("Okres")).not.toBeInTheDocument();
});
