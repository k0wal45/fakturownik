import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../../App";
import { fakeBackend } from "../../test/fixtures";
import type { BackupList, BackupPreview } from "../../types";

const list: BackupList = {
  items: [
    {
      name: "fakturownik-auto-2026-12-29-040005.zip",
      kind: "auto",
      size: 1_572_864,
      createdAt: "2026-12-29T04:00:05+01:00",
    },
  ],
  keep: 14,
  maxUpload: 1000,
};

const preview: BackupPreview = {
  token: "TOKEN",
  createdAt: "2026-12-20T10:30:00+01:00",
  appVersion: "0.2.0",
  schemaVersion: 2,
  ksefEnv: "prod",
  otherKsefEnv: true,
  counts: { invoices: 12, costs: 30, contractors: 4 },
  current: { invoices: 13, costs: 31, contractors: 5 },
};

const zip = (size = 10) => new File(["x".repeat(size)], "kopia.zip", { type: "application/x-zip-compressed" });

beforeEach(() => {
  location.hash = "#/backup";
});

test("strona ma pobieranie nowej kopii i kopii z serwera", async () => {
  fakeBackend({ "GET /api/backup": list });
  render(<App />);
  expect(await screen.findByRole("link", { name: "Pobierz kopię z 29.12.2026 04:00" })).toHaveAttribute(
    "href",
    "/api/backup/files/fakturownik-auto-2026-12-29-040005.zip",
  );
  expect(screen.getByText("dzienna, 1,5 MB")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Pobierz kopię zapasową" })).toHaveAttribute("href", "/api/backup/download");
});

test("przywracanie: sprawdzenie, podgląd, potwierdzenie", async () => {
  const calls = fakeBackend({
    "GET /api/backup": list,
    "POST /api/backup/inspect": preview,
    "POST /api/backup/restore": { saved: "fakturownik-przed-przywroceniem-2026-12-29-200000.zip" },
  });
  const posts = () => calls.filter((c) => c.method === "POST").map((c) => c.url);
  const user = userEvent.setup();
  render(<App />);
  const check = await screen.findByRole("button", { name: "Sprawdź plik" });
  expect(check).toBeDisabled();
  await user.upload(screen.getByLabelText(/^Plik kopii/), zip());
  await user.click(check);

  expect(await screen.findByRole("heading", { name: "Kopia z 20.12.2026 10:30" })).toBeInTheDocument();
  expect(screen.getByRole("row", { name: "Faktury i wersje robocze 12 13" })).toBeInTheDocument();
  expect(screen.getByText(/pochodzi ze środowiska KSeF „prod”, a ten serwer używa „test”/)).toBeInTheDocument();
  expect(screen.getByText(/Wszystkie obecne dane zostaną zastąpione/)).toBeInTheDocument();

  const replace = screen.getByRole("button", { name: "Zastąp obecne dane" });
  await user.click(replace);
  const dialog = screen.getByRole("dialog", { name: "Zastąpić wszystkie dane?" });
  expect(dialog).toHaveAccessibleDescription(/zostaną zastąpione danymi z kopii z 20\.12\.2026 10:30\./);
  await user.click(within(dialog).getByRole("button", { name: "Anuluj" }));
  expect(posts()).toEqual(["/api/backup/inspect"]);

  await user.click(replace);
  await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Zastąp dane" }));
  expect(await screen.findByText(/Dane zostały przywrócone/)).toHaveTextContent("przed-przywroceniem-2026-12-29");
  expect(calls.find((c) => c.url === "/api/backup/restore")!.body).toEqual({ token: "TOKEN" });
  expect(replace).not.toBeInTheDocument();
  await waitFor(() => expect(calls.filter((c) => c.url === "/api/backup")).toHaveLength(2));
});

test("błąd kopii jest widoczny przy polu pliku", async () => {
  const message = "Plik app.db w kopii jest uszkodzony: suma kontrolna się nie zgadza.";
  const calls = fakeBackend({
    "GET /api/backup": list,
    "POST /api/backup/inspect": { status: 422, body: { error: { code: "backup_invalid", message } } },
  });
  const user = userEvent.setup();
  render(<App />);
  const input = await screen.findByLabelText(/^Plik kopii/);
  await user.upload(input, zip());
  await user.click(screen.getByRole("button", { name: "Sprawdź plik" }));
  await waitFor(() => expect(input).toHaveAccessibleDescription(message));
  expect(screen.queryByRole("button", { name: "Zastąp obecne dane" })).not.toBeInTheDocument();

  // za dużego pliku nie ma po co wysyłać
  await user.upload(input, zip(1001));
  await user.click(screen.getByRole("button", { name: "Sprawdź plik" }));
  expect(input).toHaveAccessibleDescription(/Plik jest za duży/);
  expect(calls.filter((c) => c.method === "POST")).toHaveLength(1);
});
