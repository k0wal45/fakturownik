import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { xmlView } from "../../test/fixtures";
import type { InvoiceView } from "../../types";
import InvoiceFacts from "./InvoiceFacts";

function show(change: Partial<InvoiceView>) {
  render(<InvoiceFacts invoice={{ ...xmlView, ...change }} />);
}

/** Wartość i dopisek pod nazwą pola. */
const under = (label: string) => screen.getByText(label).parentElement!;

test("kurs i kwota w złotych przy obcej walucie", () => {
  show({});
  expect(under("Kurs waluty")).toHaveTextContent("1 EUR = 4,2815 PLN");
  expect(under("Kurs waluty")).toHaveTextContent("NBP, tabela 242/A/NBP/2026 z 14.12.2026");
  expect(screen.getByText(/^8\s220,48\sPLN$/)).toBeInTheDocument();
});

test("faktura w złotych nie ma kursu", () => {
  show({ currency: "PLN", rate: null, grossPln: "" });
  expect(screen.queryByText("Kurs waluty")).not.toBeInTheDocument();
});

test.each<[string, Partial<InvoiceView>]>([
  ["wpisany ręcznie", { rate: { rate: "4.5" } }],
  ["z pliku pobranego z KSeF", { rate: { rate: "4.5" }, hasKsefXml: true }],
  ["tymczasowy, właściwej tabeli jeszcze nie ma", { rate: { ...xmlView.rate!, provisional: true } }],
  ["Nie udało się go teraz ustalić.", { rate: null, grossPln: "" }],
  ["Pojawi się po uzupełnieniu faktury.", { rate: null, grossPln: "", status: "DRAFT" }],
  ["Plik z KSeF nie ma jednego kursu.", { rate: null, grossPln: "", hasKsefXml: true }],
])("dopisek: %s", (text, change) => {
  show(change);
  expect(under("Kurs waluty")).toHaveTextContent(text);
});
