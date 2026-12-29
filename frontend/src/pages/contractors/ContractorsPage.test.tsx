import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import App from "../../App";
import { emptyBuyer } from "../../lib/invoice";
import { fakeBackend } from "../../test/fixtures";

const contractor = {
  ...emptyBuyer,
  id: 3,
  idType: "EU_VAT",
  kodUE: "CZ",
  nrVatUE: "12345678",
  name: "Example s.r.o.",
  countryCode: "CZ",
  addressL1: "Dlouhá 1",
};

test("formularz otwiera się obok listy, a po zamknięciu oddaje fokus", async () => {
  location.hash = "#/contractors";
  const calls = fakeBackend({ "GET /api/contractors": [contractor], "PUT /api/contractors/3": contractor });
  const user = userEvent.setup();
  render(<App />);
  const row = await screen.findByRole("row", { name: /Example s\.r\.o\. CZ 12345678 VAT UE Dlouhá 1/ });
  const edit = within(row).getByRole("button", { name: "Edytuj: Example s.r.o." });
  await user.click(edit);

  const form = within(screen.getByRole("form", { name: "Edycja kontrahenta" }));
  expect(form.getByLabelText("Identyfikator nabywcy")).toHaveFocus();
  expect(row).toHaveAttribute("data-state", "selected");
  await user.click(form.getByRole("button", { name: "Anuluj" }));
  expect(screen.queryByRole("form")).not.toBeInTheDocument();
  expect(edit).toHaveFocus();

  await user.click(edit);
  await user.type(screen.getByLabelText("Nazwa nabywcy"), " 2");
  await user.click(screen.getByRole("button", { name: "Zapisz" }));
  await waitFor(() => expect(screen.queryByRole("form")).not.toBeInTheDocument());
  expect(calls.find((c) => c.method === "PUT")!.body).toMatchObject({ name: "Example s.r.o. 2" });
});
