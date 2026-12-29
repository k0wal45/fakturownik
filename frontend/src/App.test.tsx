import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import App from "./App";
import { dict } from "./test/fixtures";

const costs = { month: "2026-12", items: [], total: 0, categories: ["Biuro"] };

function json(status: number, body: unknown) {
  return Promise.resolve(new Response(JSON.stringify(body), { status }));
}

function answer(url: string) {
  if (url === "/api/dictionaries") return json(200, dict);
  return json(200, url.startsWith("/api/costs") ? costs : []);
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
      return loggedIn ? answer(url) : json(401, { error: { code: "unauthorized", message: "Zaloguj się." } });
    }),
  );
  render(<App />);
  const password = await screen.findByLabelText("Hasło");
  await userEvent.type(password, "tajne-haslo");
  await userEvent.click(screen.getByRole("button", { name: "Pokaż hasło" }));
  expect(password).toHaveAttribute("type", "text");
  await userEvent.click(screen.getByRole("button", { name: "Ukryj hasło" }));
  expect(password).toHaveAttribute("type", "password");
  await userEvent.click(screen.getByRole("button", { name: "Zaloguj" }));
  expect(await screen.findByRole("navigation", { name: "Menu" })).toBeInTheDocument();
  expect(await screen.findByText("Nie masz jeszcze faktur.")).toBeInTheDocument();
});

test("przełączenie języka zmienia interfejs i nagłówek Accept-Language", async () => {
  const fetchMock = vi.fn<(url: string, init: RequestInit) => Promise<Response>>(answer);
  vi.stubGlobal("fetch", fetchMock);
  location.hash = "#/costs";
  render(<App />);
  const language = within(await screen.findByRole("group", { name: "Język interfejsu" }));
  expect(language.getByRole("button", { name: "PL" })).toHaveAttribute("aria-pressed", "true");
  await userEvent.click(language.getByRole("button", { name: "EN" }));
  expect(language.getByRole("button", { name: "EN" })).toHaveAttribute("aria-pressed", "true");
  expect(screen.getByRole("heading", { name: "Costs" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Previous month" }));
  const headers = fetchMock.mock.lastCall![1].headers as Record<string, string>;
  expect(headers["Accept-Language"]).toBe("en");
  expect(localStorage.getItem("lang")).toBe("en");
});

test("błąd znika po przejściu na inną stronę", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) =>
      url === "/api/seller" ? json(500, { error: { code: "internal", message: "Błąd serwera." } }) : answer(url),
    ),
  );
  location.hash = "#/seller";
  render(<App />);
  expect(await screen.findByRole("alert")).toHaveTextContent("Błąd serwera.");
  await userEvent.click(screen.getByRole("link", { name: "Koszty" }));
  expect(await screen.findByRole("heading", { name: "Koszty" })).toBeInTheDocument();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

test.each([
  [0, "brak sieci", false],
  [500, "internal", false],
  [401, "unauthorized", true],
  [204, "", true],
])("wylogowanie z odpowiedzią %i", async (status, code, loggedOut) => {
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      if (url !== "/api/logout") return answer(url);
      if (status === 0) return Promise.reject(new TypeError("Failed to fetch"));
      if (status === 204) return Promise.resolve(new Response(null, { status }));
      return json(status, { error: { code, message: "Błąd serwera." } });
    }),
  );
  location.hash = "#/costs";
  render(<App />);
  await userEvent.click(await screen.findByRole("button", { name: "Wyloguj" }));
  if (loggedOut) {
    expect(await screen.findByLabelText("Hasło")).toBeInTheDocument();
  } else {
    // sesja nadal działa, więc ekran logowania wprowadzałby w błąd
    const message = status ? "Błąd serwera." : "Brak połączenia z serwerem. Spróbuj ponownie.";
    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(screen.queryByLabelText("Hasło")).not.toBeInTheDocument();
  }
});
