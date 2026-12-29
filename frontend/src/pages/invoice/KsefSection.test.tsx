import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../../App";
import { isKsefNumber } from "../../lib/checks";
import { fakeBackend, KSEF_NUMBER, savedView as saved, xmlView as view } from "../../test/fixtures";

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

test("podgląd faktury jest dostępny tylko przed wpisaniem numeru KSeF", async () => {
  fakeBackend({ "GET /api/invoices/7": view });
  const { unmount } = render(<App />);
  const link = await screen.findByRole("link", { name: "Podgląd: polski" });
  expect(link).toHaveAttribute("href", "/api/invoices/7/preview/pl");
  expect(link).toHaveAttribute("target", "_blank");
  unmount();
  fakeBackend({ "GET /api/invoices/7": saved });
  render(<App />);
  expect(await screen.findByRole("link", { name: "Pobierz XML" })).toBeInTheDocument();
  expect(screen.queryByRole("link", { name: /Podgląd/ })).not.toBeInTheDocument();
});

test("literówka w numerze nie trafia do backendu, poprawny numer zapisuje się", async () => {
  const calls = fakeBackend({ "GET /api/invoices/7": view, "POST /api/invoices/7/ksef": saved });
  const user = userEvent.setup();
  render(<App />);
  const dialog = await openDialog(user);
  const posts = () => calls.filter((c) => c.method === "POST");

  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(dialog.getByLabelText("Numer KSeF")).toHaveAccessibleDescription("Wpisz numer KSeF albo wgraj UPO.");
  await user.type(dialog.getByLabelText("Numer KSeF"), KSEF_NUMBER.replace("F629", "F628"));
  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(dialog.getByLabelText("Numer KSeF")).toBeInvalid();
  expect(posts()).toHaveLength(0);

  await user.clear(dialog.getByLabelText("Numer KSeF"));
  await user.type(dialog.getByLabelText("Numer KSeF"), ` ${KSEF_NUMBER.toLowerCase()} `);
  await user.click(dialog.getByRole("button", { name: "Zapisz" }));
  expect(await screen.findByRole("link", { name: "Sprawdź fakturę w KSeF" })).toHaveAttribute("href", saved.qrUrl);
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  expect(screen.queryByRole("link", { name: "Edytuj" })).not.toBeInTheDocument();
  expect([...posts()[0].form!.entries()]).toEqual([["ksefNumber", KSEF_NUMBER]]);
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
  render(<App />);
  const remove = await screen.findByRole("button", { name: "Usuń numer" });
  await user.click(remove);
  const dialog = screen.getByRole("dialog", { name: "Usunąć numer KSeF?" });
  expect(dialog).toHaveAccessibleDescription(/Usuniesz też UPO, plik z KSeF i gotowe PDF-y/);
  await user.click(within(dialog).getByRole("button", { name: "Anuluj" }));
  expect(dialog).not.toBeInTheDocument();
  expect(calls.some((c) => c.method === "DELETE")).toBe(false);
  await user.click(remove);
  await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Usuń numer" }));
  await waitFor(() => expect(screen.getByRole("button", { name: "Wpisz numer KSeF" })).toBeInTheDocument());
});
