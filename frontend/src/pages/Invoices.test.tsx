import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test } from "vitest";
import App from "../App";
import { fakeBackend, KSEF_NUMBER, savedView, xmlView } from "../test/fixtures";

const list = [
  { ...savedView, id: 3, number: "1/01/2027", issueDate: "2027-01-10", buyerName: "Alfa GmbH" },
  { ...xmlView, id: 2, number: "2/12/2026", issueDate: "2026-12-20", buyerName: "Beta s.r.o." },
  { ...xmlView, id: 1, status: "DRAFT", number: "", issueDate: "", buyerName: "Gamma", gross: "" },
];

beforeEach(() => {
  location.hash = "#/invoices";
});

const shown = () => screen.getAllByRole("listitem").map((li) => li.querySelector("a")!.textContent);

test("filtry historii zawężają listę", async () => {
  fakeBackend({ "GET /api/invoices": list });
  const user = userEvent.setup();
  render(<App />);
  const status = await screen.findByLabelText("Status");
  expect(shown()).toEqual(["1/01/2027", "2/12/2026", "(bez numeru)"]);

  await user.selectOptions(status, "XML_GENERATED");
  expect(shown()).toEqual(["2/12/2026"]);
  await user.selectOptions(status, "");
  await user.selectOptions(screen.getByLabelText("Miesiąc"), "01.2027");
  expect(shown()).toEqual(["1/01/2027"]);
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
