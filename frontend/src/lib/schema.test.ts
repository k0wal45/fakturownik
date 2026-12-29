import { describe, expect, test } from "vitest";
import { translate } from "../i18n";
import { dict, seller } from "../test/fixtures";
import type { Invoice } from "../types";
import { cleanNumber, validIban, validNip } from "./checks";
import { firstErrors } from "./form";
import { applyScenario, newInvoice, toPayload } from "./invoice";
import { invoiceSchema } from "./schema";

const t = translate.bind(null, "pl");
const [eu, domestic, exempt] = dict.scenarios;

function valid(): Invoice {
  const inv = newInvoice(eu, dict, seller, "2026-12-31", "1/12/2026");
  inv.buyer = {
    ...inv.buyer,
    kodUE: "CZ",
    nrVatUE: "12345678",
    name: "Example s.r.o.",
    countryCode: "CZ",
    addressL1: "Dlouhá 1",
  };
  inv.items[0] = { ...inv.items[0], name: "Usługa", quantity: "24", unitPrice: "80,00" };
  return inv;
}

function errorsOf(inv: Invoice, status: "EXEMPT" | "ACTIVE_VAT" = "EXEMPT") {
  const res = invoiceSchema(t, status).safeParse(inv);
  return res.success ? {} : firstErrors(res.error);
}

describe("walidacja formularza", () => {
  test("poprawna faktura nie ma błędów", () => {
    expect(errorsOf(valid())).toEqual({});
  });

  test("błędy pól i reguł zależnych są widoczne naraz", () => {
    const inv = valid();
    inv.number = " ";
    inv.items[0].quantity = "0";
    inv.items[0].unitPrice = "1e5";
    inv.periodFrom = "2027-01-01";
    inv.payment.iban = "PL61109010140000071219812875";
    inv.buyer.nrVatUE = "";
    expect(Object.keys(errorsOf(inv)).sort()).toEqual(
      ["buyer.nrVatUE", "items.0.quantity", "items.0.unitPrice", "number", "payment.iban", "periodTo"].sort(),
    );
  });

  test.each<[string, (inv: Invoice) => void, "EXEMPT" | "ACTIVE_VAT", string]>([
    ["zwolniony sprzedawca nie użyje 23%", (i) => (i.items[0].vatRate = "23"), "EXEMPT", "items.0.vatRate"],
    ["np II wymaga VAT UE", (i) => (i.buyer.idType = "OTHER_ID"), "EXEMPT", "items.0.vatRate"],
    ["np I nie dla firmy z UE", (i) => (i.items[0].vatRate = "np I"), "EXEMPT", "items.0.vatRate"],
    ["oo wymaga polskiego NIP", (i) => (i.items[0].vatRate = "oo"), "ACTIVE_VAT", "items.0.vatRate"],
    ["zw wymaga podstawy", (i) => (i.items[0].vatRate = "zw"), "EXEMPT", "annotations.exemption.text"],
    ["zapłacono wymaga daty", (i) => (i.payment.paid = true), "EXEMPT", "payment.paidDate"],
    [
      "kurs ręczny wymaga wartości",
      (i) => (i.exchangeRate = { mode: "MANUAL", rate: "" }),
      "EXEMPT",
      "exchangeRate.rate",
    ],
  ])("%s", (_name, change, status, field) => {
    const inv = valid();
    change(inv);
    expect(errorsOf(inv, status)).toHaveProperty([field]);
  });
});

describe("scenariusze", () => {
  test("przełączenie ustawia wartości domyślne i zachowuje wpisane dane", () => {
    const inv = applyScenario(valid(), domestic, dict);
    expect(inv).toMatchObject({
      scenario: "DOMESTIC_VAT",
      currency: "PLN",
      saleDateMode: "SINGLE_DATE",
      showPlnConversion: false,
    });
    expect(inv.buyer).toMatchObject({ idType: "PL_NIP", countryCode: "PL", name: "Example s.r.o." });
    expect(inv.items[0]).toMatchObject({ name: "Usługa", quantity: "24", vatRate: "23", unit: "szt." });
    expect(inv.annotations.reverseCharge).toBe(false);
  });

  test("własna jednostka zostaje, a zw dostaje podstawę zwolnienia", () => {
    const inv = valid();
    inv.items[0].unit = "sprint";
    const next = applyScenario(inv, exempt, dict);
    expect(next.items[0]).toMatchObject({ unit: "sprint", vatRate: "zw" });
    expect(next.annotations.exemption).toEqual({ kind: "LAW", text: "art. 113 ust. 1 ustawy o VAT" });
    expect(applyScenario(next, eu, dict).annotations.exemption).toEqual({ kind: "", text: "" });
  });
});

test("liczby są wysyłane z kropką", () => {
  const inv = valid();
  inv.items[0].unitPrice = "1 234,50";
  expect(toPayload(inv).items[0].unitPrice).toBe("1234.50");
  expect(cleanNumber("5,5")).toBe("5.5");
});

test("sumy kontrolne", () => {
  expect(validNip("PL 526-587-76-35")).toBe(true);
  expect(validNip("5265877636")).toBe(false);
  expect(validIban("61 1090 1014 0000 0712 1981 2874")).toBe(true);
  expect(validIban("CZ6508000000192000145399")).toBe(true);
  expect(validIban("PL61109010140000071219812875")).toBe(false);
});
