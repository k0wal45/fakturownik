import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import App from "../App";
import { fakeBackend } from "../test/fixtures";

test("kraj adresu wynika z identyfikatora nabywcy, a nie z poprzedniego typu", async () => {
  fakeBackend({});
  location.hash = "#/contractors";
  const user = userEvent.setup();
  render(<App />);
  await user.click(await screen.findByRole("button", { name: "Dodaj kontrahenta" }));
  const type = screen.getByLabelText("Identyfikator nabywcy");
  const country = screen.getByLabelText("Kraj");
  expect(country).toHaveValue("PL");

  await user.selectOptions(type, "OTHER_ID");
  expect(country).toHaveValue("");
  await user.selectOptions(screen.getByLabelText("Kraj, który nadał numer"), "CZ");
  expect(country).toHaveValue("CZ");
  await user.selectOptions(screen.getByLabelText("Kraj, który nadał numer"), "US");
  expect(country).toHaveValue("US");
  // kraj wybrany świadomie zostaje
  await user.selectOptions(country, "CZ");
  await user.selectOptions(screen.getByLabelText("Kraj, który nadał numer"), "PL");
  expect(country).toHaveValue("CZ");

  await user.selectOptions(type, "NONE");
  expect(country).toHaveValue("");
  await user.selectOptions(type, "EU_VAT");
  await user.selectOptions(screen.getByLabelText("Prefiks kraju"), "CZ");
  expect(country).toHaveValue("CZ");
  await user.selectOptions(type, "PL_NIP");
  expect(country).toHaveValue("PL");
});
