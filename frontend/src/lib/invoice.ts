import type { Buyer, BuyerIdType, Dictionaries, Invoice, Item, Scenario, Seller } from "../types";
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

/** Identyfikator nabywcy do pokazania, np. "NIP 5265877635"; pusty, gdy go brakuje. */
export function buyerId(b: Buyer): string {
  switch (b.idType) {
    case "PL_NIP":
      return b.nip && `NIP ${b.nip}`;
    case "EU_VAT":
      return b.nrVatUE && b.kodUE + b.nrVatUE;
    case "OTHER_ID":
      return b.nrId;
    case "NONE":
      return "";
  }
}

/** Kraj wynikający z identyfikatora nabywcy; pusty, gdy użytkownik musi go wybrać sam. */
export function countryOf(b: Buyer): string {
  switch (b.idType) {
    case "PL_NIP":
      return "PL";
    case "EU_VAT":
      return b.kodUE === "EL" ? "GR" : b.kodUE; // Grecja ma inny prefiks VAT niż kod kraju
    case "OTHER_ID":
      return b.idCountry;
    case "NONE":
      return "";
  }
}

/** Zmienia typ identyfikatora razem z krajem, żeby nie został po poprzednim typie. */
export function withIdType(b: Buyer, idType: BuyerIdType): Buyer {
  const next = { ...b, idType };
  return { ...next, countryCode: countryOf(next), ...(idType !== "PL_NIP" && { jst: false, gv: false }) };
}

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
    plnConversion: {},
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
  return {
    ...inv,
    scenario: scenario.code,
    currency: scenario.currency,
    saleDateMode: scenario.saleDateMode,
    saleDate: inv.saleDate || inv.issueDate,
    periodFrom: inv.periodFrom || inv.issueDate.slice(0, 8) + "01",
    periodTo: inv.periodTo || inv.issueDate,
    buyer: sameBuyerType ? inv.buyer : withIdType(inv.buyer, scenario.buyerIdType),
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
    plnConversion: {},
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
