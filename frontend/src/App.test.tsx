import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import App from "./App";

const costs = { month: "2026-12", items: [], total: 0, categories: ["Biuro"] };

function json(status: number, body: unknown) {
  return Promise.resolve(new Response(JSON.stringify(body), { status }));
}

test("bez sesji pokazuje logowanie, a po zalogowaniu aplikację", async () => {
  let loggedIn = false;
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      if (url === "/api/login") {
        loggedIn = true;
        return Promise.resolve(new Response(null, { status: 204 }));
      }
      return loggedIn ? json(200, costs) : json(401, { error: { code: "unauthorized", message: "Zaloguj się." } });
    }),
  );
  render(<App />);
  await userEvent.type(await screen.findByLabelText("Hasło"), "tajne-haslo");
  await userEvent.click(screen.getByRole("button", { name: "Zaloguj" }));
  expect(await screen.findByRole("navigation", { name: "Menu" })).toBeInTheDocument();
});

test("przełączenie języka zmienia interfejs i nagłówek Accept-Language", async () => {
  const fetchMock = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(() => json(200, costs));
  vi.stubGlobal("fetch", fetchMock);
  location.hash = "#/costs";
  render(<App />);
  await userEvent.selectOptions(await screen.findByLabelText("Język interfejsu"), "en");
  expect(screen.getByRole("heading", { name: "Costs" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Previous month" }));
  const headers = fetchMock.mock.lastCall![1].headers as Record<string, string>;
  expect(headers["Accept-Language"]).toBe("en");
  expect(localStorage.getItem("lang")).toBe("en");
});
