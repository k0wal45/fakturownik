import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../../App";
import { fakeBackend, savedView, xmlView } from "../../test/fixtures";

beforeEach(() => {
  location.hash = "#/invoices/7";
});

const withFiles = {
  ...savedView,
  status: "PDF_GENERATED",
  files: [
    { lang: "cs-pl", createdAt: "", url: "/api/invoices/7/pdf/cs-pl" },
    { lang: "pl", createdAt: "", url: "/api/invoices/7/pdf/pl" },
  ],
};

test("bez numeru KSeF nie ma tworzenia PDF", async () => {
  fakeBackend({ "GET /api/invoices/7": xmlView });
  render(<App />);
  expect(await screen.findByText(/PDF utworzysz po wpisaniu numeru KSeF/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Utwórz PDF" })).not.toBeInTheDocument();
});

test("poza KSeF PDF powstaje od razu", async () => {
  fakeBackend({ "GET /api/invoices/7": { ...xmlView, outsideKsef: true } });
  render(<App />);
  expect(await screen.findByRole("button", { name: "Utwórz PDF" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Wpisz numer KSeF" })).not.toBeInTheDocument();
});

test("poza KSeF od 2027 r. PDF wymaga potwierdzenia", async () => {
  const outside = { ...xmlView, outsideKsef: true, issueDate: "2026-12-31" };
  fakeBackend({ "GET /api/invoices/7": outside });
  const { unmount } = render(<App />);
  expect(await screen.findByRole("button", { name: "Utwórz PDF" })).toBeEnabled();
  expect(screen.queryByText(/faktury trzeba wystawiać w KSeF/)).not.toBeInTheDocument();
  unmount();

  const calls = fakeBackend({
    "GET /api/invoices/7": { ...outside, issueDate: "2027-01-01" },
    "POST /api/invoices/7/pdf": withFiles,
  });
  const user = userEvent.setup();
  render(<App />);
  expect(await screen.findByText("Od 01.01.2027 faktury trzeba wystawiać w KSeF.")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Utwórz PDF" })).toBeDisabled();
  await user.click(screen.getByLabelText(/^Rozumiem/));
  await user.click(screen.getByRole("button", { name: "Utwórz PDF" }));
  expect(calls.find((c) => c.method === "POST")!.body).toMatchObject({ outsideConfirmed: true });
});

test("domyślnie angielski z polską wersją i przeliczeniem", async () => {
  const calls = fakeBackend({ "GET /api/invoices/7": savedView, "POST /api/invoices/7/pdf": withFiles });
  const user = userEvent.setup();
  render(<App />);
  await user.click(await screen.findByRole("button", { name: "Utwórz PDF" }));
  expect(calls.find((c) => c.method === "POST")!.body).toEqual({
    languages: ["en"],
    bilingual: false,
    includePolish: true,
    plnConversion: ["en", "pl"],
    outsideConfirmed: false,
  });
  expect(await screen.findByRole("link", { name: "Pobierz PDF: czeski + polski" })).toHaveAttribute(
    "href",
    "/api/invoices/7/pdf/cs-pl",
  );
  expect(screen.getByRole("link", { name: "Pobierz PDF: polski" })).toBeInTheDocument();
});

test("wybór polskiego ukrywa opcje drugiego języka", async () => {
  const calls = fakeBackend({ "GET /api/invoices/7": savedView, "POST /api/invoices/7/pdf": withFiles });
  const user = userEvent.setup();
  render(<App />);
  await user.selectOptions(await screen.findByLabelText("Język"), "cs");
  await user.click(screen.getByLabelText("Wersja dwujęzyczna (z polskim)"));
  await user.selectOptions(screen.getByLabelText("Język"), "pl");
  expect(screen.queryByLabelText("Wersja dwujęzyczna (z polskim)")).not.toBeInTheDocument();
  await user.click(screen.getByLabelText("Pokaż przeliczenie na złote"));
  await user.click(screen.getByRole("button", { name: "Utwórz PDF" }));
  expect(calls.find((c) => c.method === "POST")!.body).toMatchObject({
    languages: ["pl"],
    bilingual: false,
    plnConversion: [],
  });
});

test("przeliczenie tylko w wybranej wersji", async () => {
  const calls = fakeBackend({
    "GET /api/invoices/7": { ...savedView, plnConversion: { main: false, polish: true } },
    "POST /api/invoices/7/pdf": withFiles,
  });
  const user = userEvent.setup();
  render(<App />);
  // stan początkowy to wybór zapamiętany dla kontrahenta
  expect(await screen.findByLabelText("Pokaż przeliczenie na złote: angielski")).not.toBeChecked();
  expect(screen.getByLabelText("Pokaż przeliczenie na złote: polski")).toBeChecked();
  await user.click(screen.getByRole("button", { name: "Utwórz PDF" }));

  await user.click(screen.getByLabelText("Wersja dwujęzyczna (z polskim)"));
  await user.click(screen.getByLabelText("Pokaż przeliczenie na złote: angielski + polski"));
  await user.click(screen.getByLabelText("Pokaż przeliczenie na złote: polski"));
  await user.click(screen.getByRole("button", { name: "Utwórz PDF ponownie" }));
  const sent = calls.filter((c) => c.method === "POST").map((c) => c.body);
  expect(sent).toMatchObject([{ plnConversion: ["pl"] }, { plnConversion: ["en-pl"] }]);
});

test("faktura w złotych nie ma wyboru przeliczenia", async () => {
  const calls = fakeBackend({
    "GET /api/invoices/7": { ...savedView, currency: "PLN", rate: null, grossPln: "" },
    "POST /api/invoices/7/pdf": withFiles,
  });
  const user = userEvent.setup();
  render(<App />);
  const create = await screen.findByRole("button", { name: "Utwórz PDF" });
  expect(screen.queryByLabelText(/przeliczenie na złote/)).not.toBeInTheDocument();
  await user.click(create);
  expect(calls.find((c) => c.method === "POST")!.body).toMatchObject({ plnConversion: [] });
});
