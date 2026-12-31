import { z } from "zod";
import type { Translate } from "../i18n";
import {
  BUYER_ID_TYPES,
  EXEMPTION_KINDS,
  VAT_RATES,
  type Buyer,
  type Invoice,
  type Seller,
  type VatStatus,
} from "../types";
import { cleanId, cleanNumber, validIban, validNip } from "./checks";

// zod przyspiesza sprawdzanie przez new Function, czego nasza polityka CSP zabrania
z.config({ jitless: true });

// Reguły powielają backend (internal/model/validate.go), żeby błędy było widać
// od razu. Rozstrzyga zawsze backend.

function fields(t: Translate) {
  const text = (max: number, required = false) =>
    z
      .string()
      .refine((v) => !required || v.trim() !== "", t("v.required"))
      .refine((v) => v.trim().length <= max, t("v.max", { max }));
  const optional = (check: (v: string) => boolean, message: string) =>
    z.string().refine((v) => v.trim() === "" || check(v), message);
  return {
    text,
    date: (required = false) =>
      z.string().refine((v) => (v === "" ? !required : /^\d{4}-\d\d-\d\d$/.test(v)), t("v.required")),
    email: optional((v) => /^[^\s@]+@[^\s@]+$/.test(v.trim()), t("v.email")),
    iban: optional(validIban, t("v.iban")),
    swift: optional((v) => /^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$/.test(cleanId(v)), t("v.swift")),
    decimal: (fraction: number, positive: boolean, message: string) =>
      z.string().refine((v) => {
        const n = cleanNumber(v);
        return new RegExp(`^\\d{1,9}(\\.\\d{1,${fraction}})?$`).test(n) && (!positive || /[1-9]/.test(n));
      }, message),
  };
}

export function sellerSchema(t: Translate): z.ZodType<Seller> {
  const f = fields(t);
  return z.object({
    nip: z.string().refine(validNip, t("v.nip")),
    name: f.text(512, true),
    countryCode: f.text(2, true),
    addressL1: f.text(512, true),
    addressL2: f.text(512),
    email: f.email,
    phone: f.text(16),
    vatStatus: z.enum(["ACTIVE_VAT", "EXEMPT"]),
    iban: f.iban,
    swift: f.swift,
    bankName: f.text(256),
  });
}

export function buyerSchema(t: Translate): z.ZodType<Buyer, Buyer> {
  const f = fields(t);
  return z
    .object({
      idType: z.enum(BUYER_ID_TYPES),
      nip: z.string(),
      kodUE: z.string(),
      nrVatUE: z.string(),
      idCountry: z.string(),
      nrId: z.string(),
      name: f.text(512, true),
      countryCode: f.text(2, true),
      addressL1: f.text(512, true),
      addressL2: f.text(512),
      email: f.email,
      phone: f.text(16),
      jst: z.boolean(),
      gv: z.boolean(),
    })
    .superRefine((b, ctx) => {
      const issue = (path: keyof Buyer, message: string) => ctx.addIssue({ code: "custom", path: [path], message });
      if (b.idType === "PL_NIP" && !validNip(b.nip)) issue("nip", t("v.nip"));
      if (b.idType === "EU_VAT") {
        if (b.kodUE === "") issue("kodUE", t("v.required"));
        else if (b.kodUE === "PL") issue("kodUE", t("v.plAsEu"));
        if (!/^[A-Z0-9+*]{2,14}$/.test(cleanId(b.nrVatUE))) issue("nrVatUE", t("v.vatUE"));
      }
      if (b.idType === "OTHER_ID" && (b.nrId.trim() === "" || b.nrId.trim().length > 50))
        issue("nrId", t("v.required"));
    });
}

export function invoiceSchema(t: Translate, vatStatus: VatStatus | undefined): z.ZodType<Invoice, Invoice> {
  const f = fields(t);
  return z
    .object({
      scenario: z.string(),
      outsideKsef: z.boolean(),
      invoiceType: z.string(),
      number: f.text(256, true),
      issueDate: f.date(true),
      issuePlace: f.text(256),
      saleDateMode: z.enum(["SINGLE_DATE", "PERIOD"]),
      saleDate: f.date(),
      periodFrom: f.date(),
      periodTo: f.date(),
      currency: f.text(3, true),
      buyer: buyerSchema(t),
      items: z.array(
        z.object({
          name: f.text(512, true),
          unit: f.text(256, true),
          quantity: f.decimal(6, true, t("v.quantity")),
          unitPrice: f.decimal(8, false, t("v.unitPrice")),
          vatRate: z.enum(VAT_RATES),
          gtu: z.string(),
          pkwiu: f.text(50),
          cn: f.text(50),
        }),
      ),
      notes: z.array(z.object({ key: f.text(256, true), value: f.text(256, true) })),
      annotations: z.object({
        cashMethod: z.boolean(),
        selfBilling: z.boolean(),
        reverseCharge: z.boolean(),
        splitPayment: z.boolean(),
        triangular: z.boolean(),
        exemption: z.object({ kind: z.enum([...EXEMPTION_KINDS, ""]), text: f.text(256) }),
      }),
      payment: z.object({
        dueDate: f.date(),
        method: z.string(),
        iban: f.iban,
        swift: f.swift,
        bankName: f.text(256),
        paid: z.boolean(),
        paidDate: f.date(),
      }),
      exchangeRate: z.object({ mode: z.enum(["NBP", "MANUAL"]), rate: z.string() }),
      showPlnConversion: z.boolean(),
      plnConversion: z.object({ main: z.boolean().optional(), polish: z.boolean().optional() }),
    })
    .superRefine((inv, ctx) => {
      const issue = (path: string, message: string) => ctx.addIssue({ code: "custom", path: path.split("."), message });
      if (inv.saleDateMode === "PERIOD") {
        if (inv.periodFrom === "") issue("periodFrom", t("v.required"));
        if (inv.periodTo === "") issue("periodTo", t("v.required"));
        else if (inv.periodFrom > inv.periodTo) issue("periodTo", t("v.period"));
      }
      inv.items.forEach((item, i) => {
        const problem = rateProblem(item.vatRate, inv.buyer, vatStatus, t);
        if (problem) issue(`items.${i}.vatRate`, problem);
      });
      if (inv.items.some((i) => i.vatRate === "zw")) {
        const { kind, text } = inv.annotations.exemption;
        if (kind === "") issue("annotations.exemption.kind", t("v.required"));
        if (text.trim() === "") issue("annotations.exemption.text", t("v.required"));
        else if (text.includes("…")) issue("annotations.exemption.text", t("v.exemptionPoint"));
      }
      if (inv.payment.paid && inv.payment.paidDate === "") issue("payment.paidDate", t("v.required"));
      if (inv.payment.iban.trim() === "" && inv.payment.swift.trim() + inv.payment.bankName.trim() !== "")
        issue("payment.iban", t("v.required"));
      if (inv.currency !== "PLN" && inv.exchangeRate.mode === "MANUAL") {
        const rate = cleanNumber(inv.exchangeRate.rate);
        if (!/^\d{1,9}(\.\d{1,6})?$/.test(rate) || !/[1-9]/.test(rate)) issue("exchangeRate.rate", t("v.rate"));
      }
    });
}

/** Zgodność stawki ze sprzedawcą i nabywcą. */
export function rateProblem(
  rate: Invoice["items"][number]["vatRate"],
  buyer: Buyer,
  vatStatus: VatStatus | undefined,
  t: Translate,
) {
  if (vatStatus === "EXEMPT" && !["zw", "np I", "np II"].includes(rate)) return t("v.exemptSeller");
  const euBuyer = buyer.idType === "EU_VAT" && buyer.kodUE !== "PL";
  if (rate === "np II" && (!euBuyer || buyer.kodUE === "XI")) return t("v.npII");
  if (rate === "np I" && (buyer.idType === "PL_NIP" || buyer.idType === "EU_VAT")) return t("v.npI");
  if (rate === "0 WDT" && !euBuyer) return t("v.wdt");
  if (rate === "oo" && buyer.idType !== "PL_NIP") return t("v.oo");
  return "";
}
