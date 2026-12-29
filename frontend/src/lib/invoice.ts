import type { Buyer, Dictionaries, Invoice, Item, Scenario, Seller } from "../types";
import { cleanNumber } from "./checks";
import { addDays } from "./dates";

export const emptyBuyer: Buyer = {
  idType: "PL_NIP",
  nip: "",
  kodUE: "",
  nrVatUE: "",
  idCountry: "",
  nrId: "",
  name: "",
  countryCode: "PL",
  addressL1: "",
  addressL2: "",
  email: "",
  phone: "",
  jst: false,
  gv: false,
};

export const emptySeller: Seller = {
  nip: "",
  name: "",
  countryCode: "PL",
  addressL1: "",
  addressL2: "",
  email: "",
  phone: "",
  vatStatus: "ACTIVE_VAT",
  iban: "",
  swift: "",
  bankName: "",
};

export function emptyItem(scenario: Scenario): Item {
  return {
    name: "",
    unit: scenario.unit,
    quantity: "1",
    unitPrice: "",
    vatRate: scenario.vatRates[0],
    gtu: "",
    pkwiu: "",
    cn: "",
  };
}

/** Nowa faktura według presetu scenariusza. */
export function newInvoice(
  scenario: Scenario,
  dict: Dictionaries,
  seller: Seller | null,
  today: string,
  number: string,
): Invoice {
  const base: Invoice = {
    scenario: scenario.code,
    outsideKsef: false,
    invoiceType: "VAT",
    number,
    issueDate: today,
    issuePlace: "",
    saleDateMode: scenario.saleDateMode,
    saleDate: today,
    periodFrom: today.slice(0, 8) + "01",
    periodTo: today,
    currency: scenario.currency,
    buyer: emptyBuyer,
    items: [emptyItem(scenario)],
    notes: [],
    annotations: {
      cashMethod: false,
      selfBilling: false,
      reverseCharge: false,
      splitPayment: false,
      triangular: false,
      exemption: { kind: "", text: "" },
    },
    payment: {
      dueDate: addDays(today, 14),
      method: "6",
      iban: seller?.iban ?? "",
      swift: seller?.swift ?? "",
      bankName: seller?.bankName ?? "",
      paid: false,
      paidDate: "",
    },
    exchangeRate: { mode: "NBP", rate: "" },
    showPlnConversion: false,
  };
  return applyScenario(base, scenario, dict);
}

/**
 * Przełącza scenariusz: ustawia jego wartości domyślne, a zachowuje to, co
 * użytkownik wpisał sam (nazwy, ilości, ceny, dane nabywcy).
 */
export function applyScenario(inv: Invoice, scenario: Scenario, dict: Dictionaries): Invoice {
  const previous = dict.scenarios.find((s) => s.code === inv.scenario);
  const vatRate = scenario.vatRates[0];
  const exempt = vatRate === "zw";
  const sameBuyerType = inv.buyer.idType === scenario.buyerIdType;
  const homeCountry = scenario.buyerIdType === "PL_NIP" ? "PL" : "";
  return {
    ...inv,
    scenario: scenario.code,
    currency: scenario.currency,
    saleDateMode: scenario.saleDateMode,
    saleDate: inv.saleDate || inv.issueDate,
    periodFrom: inv.periodFrom || inv.issueDate.slice(0, 8) + "01",
    periodTo: inv.periodTo || inv.issueDate,
    buyer: sameBuyerType
      ? inv.buyer
      : { ...inv.buyer, idType: scenario.buyerIdType, countryCode: homeCountry, jst: false, gv: false },
    items: inv.items.map((item) => ({
      ...item,
      vatRate: scenario.vatRates.includes(item.vatRate) ? item.vatRate : vatRate,
      unit: item.unit === "" || item.unit === previous?.unit ? scenario.unit : item.unit,
    })),
    annotations: {
      ...inv.annotations,
      reverseCharge: scenario.reverseCharge,
      triangular: false,
      splitPayment: false,
      exemption: exempt ? { kind: "LAW", text: dict.exemptionBases[0] } : { kind: "", text: "" },
    },
    exchangeRate: { mode: "NBP", rate: "" },
    showPlnConversion: scenario.currency !== "PLN",
  };
}

/** Dane do wysłania: liczby z kropką i bez spacji. */
export function toPayload(inv: Invoice): Invoice {
  return {
    ...inv,
    items: inv.items.map((i) => ({ ...i, quantity: cleanNumber(i.quantity), unitPrice: cleanNumber(i.unitPrice) })),
    exchangeRate: { ...inv.exchangeRate, rate: cleanNumber(inv.exchangeRate.rate) },
  };
}
