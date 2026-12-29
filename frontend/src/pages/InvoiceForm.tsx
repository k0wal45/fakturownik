import { zodResolver } from "@hookform/resolvers/zod";
import { useCallback, useMemo, useRef, useState } from "react";
import { useFieldArray, useForm, useWatch, type FieldPath } from "react-hook-form";
import { api, ApiError } from "../api";
import BuyerFields from "../components/BuyerFields";
import Field from "../components/Field";
import OutsideKsefWarning from "../components/OutsideKsefWarning";
import { translate, useLang, useT } from "../i18n";
import { addDays, daysBetween, formatDate, MIN_DATE, todayISO } from "../lib/dates";
import { focusFirstError } from "../lib/form";
import { applyScenario, emptyItem, newInvoice, toPayload } from "../lib/invoice";
import { formatAmount } from "../lib/money";
import { navigate } from "../lib/route";
import { invoiceSchema } from "../lib/schema";
import { useLoad } from "../lib/useLoad";
import { usePreview } from "../lib/usePreview";
import {
  EXEMPTION_KINDS,
  type Buyer,
  type Contractor,
  type Dictionaries,
  type Invoice,
  type InvoiceView,
  type Preview,
  type Seller,
} from "../types";
import { buyerId } from "./Contractors";

type Props = {
  dict: Dictionaries;
  id: number;
  onIssued: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Formularz nowej faktury (id = 0) albo edycja istniejącej. */
export default function InvoiceFormPage({ dict, id, onIssued, onError }: Props) {
  const t = useT();
  const load = useCallback(async () => {
    const [seller, contractors, existing, next] = await Promise.all([
      api.seller(),
      api.contractors(),
      id ? api.invoice(id) : null,
      id ? null : api.nextNumber(todayISO()),
    ]);
    return { seller, contractors, existing, number: next?.number ?? "" };
  }, [id]);
  const { data } = useLoad(load, onError);
  if (!data) return <p className="muted">{t("app.loading")}</p>;
  return <InvoiceForm {...data} dict={dict} id={id} onIssued={onIssued} onError={onError} />;
}

type FormProps = Props & {
  seller: Seller | null;
  contractors: Contractor[];
  existing: InvoiceView | null;
  number: string;
};

function InvoiceForm({ dict, id, seller, contractors, existing, number, onIssued, onError }: FormProps) {
  const t = useT();
  const lang = useLang();
  const schema = useMemo(() => invoiceSchema((k, p) => translate(lang, k, p), seller?.vatStatus), [lang, seller]);
  const [initial] = useState(
    () => existing?.invoice ?? newInvoice(dict.scenarios[0], dict, seller, todayISO(), number),
  );
  const form = useForm<Invoice>({ defaultValues: initial, resolver: zodResolver(schema) });
  const {
    register,
    control,
    getValues,
    setValue,
    formState: { errors, isSubmitting, isSubmitted },
  } = form;
  const values = useWatch({ control }) as Invoice;
  const items = useFieldArray({ control, name: "items" });
  const notes = useFieldArray({ control, name: "notes" });
  const preview = usePreview(values, id, lang, onError);
  const [allRates, setAllRates] = useState(false);
  const [problems, setProblems] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);
  const busy = saving || isSubmitting;
  const suggested = useRef({ number, issueDate: initial.issueDate });

  const scenario = dict.scenarios.find((s) => s.code === values.scenario) ?? dict.scenarios[0];
  const usesRate = (...codes: string[]) => values.items.some((i) => codes.includes(i.vatRate));
  const reverseForced = usesRate("np II", "oo");
  const foreign = values.currency !== "PLN";

  function changeScenario(code: string) {
    const next = dict.scenarios.find((s) => s.code === code);
    if (next) form.reset(applyScenario(getValues(), next, dict), { keepDefaultValues: true });
    setProblems([]);
  }

  function changeBuyer(patch: Partial<Buyer>) {
    const buyer = { ...getValues("buyer"), ...patch };
    setValue("buyer", buyer, { shouldDirty: true, shouldValidate: isSubmitted });
    // dla innych nabywców to pole jest ukryte, więc nie dałoby się go odznaczyć
    if (buyer.idType !== "EU_VAT") setValue("annotations.triangular", false);
  }

  /** Po zmianie daty: ten sam odstęp do terminu płatności i numer z nowego miesiąca. */
  async function issueDateChanged(date: string) {
    // w trakcie wpisywania roku przeglądarka zgłasza daty typu 0002-12-29
    if (date < MIN_DATE) return;
    const before = suggested.current;
    suggested.current = { ...before, issueDate: date };
    const due = getValues("payment.dueDate");
    if (due) setValue("payment.dueDate", addDays(date, daysBetween(before.issueDate, due)));
    if (getValues("number") !== before.number || date.slice(0, 7) === before.issueDate.slice(0, 7)) return;
    try {
      const next = await api.nextNumber(date);
      if (getValues("number") !== before.number || suggested.current.issueDate !== date) return;
      setValue("number", next.number);
      suggested.current = { number: next.number, issueDate: date };
    } catch (e) {
      onError(e);
    }
  }

  async function send(inv: Invoice, draft: boolean) {
    setProblems([]);
    setSaving(true); // po udanym zapisie zostaje: strona i tak się zmienia
    try {
      const saved = await api.saveInvoice(toPayload(inv), id, draft);
      if (!draft) onIssued(saved);
      navigate(draft ? "invoices" : `invoices/${saved.id}`);
    } catch (e) {
      setSaving(false);
      if (!(e instanceof ApiError) || e.status !== 422) {
        onError(e);
        return;
      }
      for (const [path, message] of Object.entries(e.fields)) {
        if (path !== "seller" && path !== "items")
          form.setError(path as FieldPath<Invoice>, { type: "server", message });
      }
      setProblems([e.message, ...Object.values(e.fields), ...e.details]);
      focusFirstError();
    }
  }

  const submit = form.handleSubmit(
    (inv) => send(inv, false),
    () => {
      setProblems([t("form.hasErrors")]);
      focusFirstError();
    },
  );

  const buyerErrors = Object.fromEntries(
    Object.entries(errors.buyer ?? {}).map(([k, v]) => [k, (v as { message?: string }).message]),
  );
  const numberError = errors.number?.message ?? (values.number ? preview?.fields.number : undefined);
  // brak kursu z NBP widać od razu, a nie dopiero po „Generuj XML”
  const rateError =
    errors.exchangeRate?.rate?.message ??
    (values.exchangeRate.mode === "NBP" ? preview?.fields["exchangeRate.rate"] : undefined);

  return (
    <main className="stack">
      <h1>{id ? t("form.editTitle", { number: existing?.number || t("invoices.noNumber") }) : t("form.newTitle")}</h1>
      {existing?.status === "XML_GENERATED" && !existing.outsideKsef && <p className="note">{t("form.resent")}</p>}
      <form className="stack" onSubmit={submit} noValidate>
        <section className="card form">
          <Field label={t("form.scenario")}>
            {(p) => (
              <select {...p} value={values.scenario} onChange={(e) => changeScenario(e.target.value)}>
                {dict.scenarios.map((s) => (
                  <option key={s.code} value={s.code}>
                    {s.label[lang]}
                  </option>
                ))}
              </select>
            )}
          </Field>
          <div className="checks">
            <label>
              <input type="checkbox" {...register("outsideKsef")} />
              {t("form.outsideKsef")}
            </label>
          </div>
          {values.outsideKsef && values.issueDate >= dict.ksef.onlyFrom && (
            <OutsideKsefWarning from={dict.ksef.onlyFrom} />
          )}
        </section>

        <section className="card">
          <h2>{t("form.seller")}</h2>
          {seller ? (
            <p>
              <strong>{seller.name}</strong>
              <br />
              NIP {seller.nip}, {[seller.addressL1, seller.addressL2].filter(Boolean).join(", ")}
              <br />
              <span className="muted">{t(seller.vatStatus === "EXEMPT" ? "seller.exempt" : "seller.active")}</span>
            </p>
          ) : (
            <p className="field-error">{t("form.sellerMissing")}</p>
          )}
          <a href="#/seller">{t("form.sellerEdit")}</a>
        </section>

        <section className="card form">
          <h2>{t("form.buyer")}</h2>
          {contractors.length > 0 && (
            <Field label={t("form.savedContractor")}>
              {(p) => (
                <select
                  {...p}
                  value=""
                  onChange={(e) => {
                    const found = contractors.find((c) => String(c.id) === e.target.value);
                    if (!found) return;
                    const { id, ...buyer } = found;
                    changeBuyer(buyer);
                  }}
                >
                  <option value="">{t("common.choose")}</option>
                  {contractors.map((c) => (
                    <option key={c.id} value={c.id}>
                      {[c.name, buyerId(c)].filter(Boolean).join(" – ")}
                    </option>
                  ))}
                </select>
              )}
            </Field>
          )}
          <BuyerFields value={values.buyer} errors={buyerErrors} dict={dict} onChange={changeBuyer} />
        </section>

        <section className="card form">
          <h2>{t("form.details")}</h2>
          <div className="grid">
            <Field label={t("form.number")} error={numberError}>
              {(p) => <input {...p} {...register("number")} />}
            </Field>
            <Field label={t("form.type")} error={errors.invoiceType?.message}>
              {(p) => (
                <select {...p} {...register("invoiceType")}>
                  {dict.invoiceTypes.map((o) => (
                    <option key={o.code} value={o.code} disabled={!o.enabled}>
                      {o.label[lang]}
                      {!o.enabled && ` (${t("form.soon")})`}
                    </option>
                  ))}
                </select>
              )}
            </Field>
            <Field label={t("form.issueDate")} error={errors.issueDate?.message}>
              {(p) => (
                <input
                  {...p}
                  type="date"
                  {...register("issueDate", {
                    onChange: (e: { target: { value: string } }) => void issueDateChanged(e.target.value),
                  })}
                />
              )}
            </Field>
            <Field label={t("form.issuePlace")} error={errors.issuePlace?.message} hint={t("common.optional")}>
              {(p) => <input {...p} {...register("issuePlace")} />}
            </Field>
            <Field label={t("form.saleMode")}>
              {(p) => (
                <select {...p} {...register("saleDateMode")}>
                  <option value="SINGLE_DATE">{t("form.SINGLE_DATE")}</option>
                  <option value="PERIOD">{t("form.PERIOD")}</option>
                </select>
              )}
            </Field>
            {values.saleDateMode === "SINGLE_DATE" ? (
              <Field label={t("form.saleDate")} error={errors.saleDate?.message}>
                {(p) => <input {...p} type="date" {...register("saleDate")} />}
              </Field>
            ) : (
              <div className="grid period">
                <Field label={t("form.periodFrom")} error={errors.periodFrom?.message}>
                  {(p) => <input {...p} type="date" {...register("periodFrom")} />}
                </Field>
                <Field label={t("form.periodTo")} error={errors.periodTo?.message}>
                  {(p) => <input {...p} type="date" {...register("periodTo")} />}
                </Field>
              </div>
            )}
            <Field label={t("form.currency")} error={errors.currency?.message}>
              {(p) => (
                <select
                  {...p}
                  {...register("currency", {
                    onChange: (e: { target: { value: string } }) =>
                      setValue("showPlnConversion", e.target.value !== "PLN"),
                  })}
                >
                  {dict.currencies.map((c) => (
                    <option key={c}>{c}</option>
                  ))}
                </select>
              )}
            </Field>
            {foreign && (
              <Field
                label={t("form.rate")}
                hint={values.exchangeRate.mode === "NBP" ? rateText(preview, t) : undefined}
              >
                {(p) => (
                  <select {...p} {...register("exchangeRate.mode")}>
                    <option value="NBP">{t("form.rateNBP")}</option>
                    <option value="MANUAL">{t("form.rateManual")}</option>
                  </select>
                )}
              </Field>
            )}
            {foreign && (values.exchangeRate.mode === "MANUAL" || rateError) && (
              <Field label={t("form.rateValue", { currency: values.currency })} error={rateError}>
                {(p) => (
                  <input
                    {...p}
                    inputMode="decimal"
                    {...register("exchangeRate.rate", { onChange: () => setValue("exchangeRate.mode", "MANUAL") })}
                  />
                )}
              </Field>
            )}
          </div>
          {foreign && (
            <div className="checks">
              <label>
                <input type="checkbox" {...register("showPlnConversion")} />
                {t("form.showPln")}
              </label>
            </div>
          )}
          <fieldset className="notes">
            <legend>{t("form.notes")}</legend>
            {notes.fields.map((n, i) => (
              <div className="grid note-row" key={n.id}>
                <Field label={t("form.noteKey")} error={errors.notes?.[i]?.key?.message}>
                  {(p) => <input {...p} placeholder={t("form.noteKeyHint")} {...register(`notes.${i}.key`)} />}
                </Field>
                <Field label={t("form.noteValue")} error={errors.notes?.[i]?.value?.message}>
                  {(p) => <input {...p} placeholder={t("form.noteValueHint")} {...register(`notes.${i}.value`)} />}
                </Field>
                <button type="button" className="danger" onClick={() => notes.remove(i)}>
                  {t("common.delete")}
                </button>
              </div>
            ))}
            <button type="button" onClick={() => notes.append({ key: "", value: "" })}>
              {t("form.addNote")}
            </button>
          </fieldset>
        </section>

        <section className="card form">
          <h2>{t("form.items")}</h2>
          <datalist id="units">
            {dict.units.map((u) => (
              <option key={u} value={u} />
            ))}
          </datalist>
          {items.fields.map((row, i) => {
            const e = errors.items?.[i];
            const net = preview?.totals?.lineNet[i];
            const rate = values.items[i]?.vatRate;
            return (
              <fieldset key={row.id} className="item">
                <legend>{t("form.itemNo", { n: i + 1 })}</legend>
                <div className="item-grid">
                  <div className="item-name">
                    <Field label={t("form.itemName")} error={e?.name?.message}>
                      {(p) => <input {...p} {...register(`items.${i}.name`)} />}
                    </Field>
                  </div>
                  <Field label={t("form.unit")} error={e?.unit?.message}>
                    {(p) => <input {...p} list="units" {...register(`items.${i}.unit`)} />}
                  </Field>
                  <Field label={t("form.quantity")} error={e?.quantity?.message}>
                    {(p) => <input {...p} inputMode="decimal" {...register(`items.${i}.quantity`)} />}
                  </Field>
                  <Field label={t("form.unitPrice")} error={e?.unitPrice?.message}>
                    {(p) => <input {...p} inputMode="decimal" {...register(`items.${i}.unitPrice`)} />}
                  </Field>
                  <Field label={t("form.vatRate")} error={e?.vatRate?.message}>
                    {(p) => (
                      <select {...p} {...register(`items.${i}.vatRate`)}>
                        {dict.vatRates
                          .filter((r) => allRates || r.code === rate || scenario.vatRates.includes(r.code))
                          .map((r) => (
                            <option key={r.code} value={r.code}>
                              {r.label[lang]}
                            </option>
                          ))}
                      </select>
                    )}
                  </Field>
                </div>
                <details open={e?.gtu || e?.pkwiu || e?.cn ? true : undefined}>
                  <summary>{t("form.codes")}</summary>
                  <div className="item-grid">
                    <Field label="GTU" error={e?.gtu?.message}>
                      {(p) => (
                        <select {...p} {...register(`items.${i}.gtu`)}>
                          <option value="">{t("form.none")}</option>
                          {dict.gtu.map((g) => (
                            <option key={g}>{g}</option>
                          ))}
                        </select>
                      )}
                    </Field>
                    <Field label="PKWiU" error={e?.pkwiu?.message}>
                      {(p) => <input {...p} {...register(`items.${i}.pkwiu`)} />}
                    </Field>
                    <Field label="CN" error={e?.cn?.message}>
                      {(p) => <input {...p} {...register(`items.${i}.cn`)} />}
                    </Field>
                  </div>
                </details>
                <div className="item-foot">
                  <span>
                    {t("form.net")}: <strong>{net ? formatAmount(net, values.currency, lang) : "—"}</strong>
                  </span>
                  {items.fields.length > 1 && (
                    <button type="button" className="danger" onClick={() => items.remove(i)}>
                      {t("form.removeItem", { n: i + 1 })}
                    </button>
                  )}
                </div>
              </fieldset>
            );
          })}
          <div className="actions">
            <button type="button" onClick={() => items.append(emptyItem(scenario))}>
              {t("form.addItem")}
            </button>
            <label className="check">
              <input type="checkbox" checked={allRates} onChange={(e) => setAllRates(e.target.checked)} />
              {t("form.allRates")}
            </label>
          </div>
          {usesRate("zw") && (
            <fieldset className="grid">
              <legend>{t("form.exemption")}</legend>
              <datalist id="exemptions">
                {dict.exemptionBases.map((b) => (
                  <option key={b} value={b} />
                ))}
              </datalist>
              <Field label={t("form.exemptionKind")} error={errors.annotations?.exemption?.kind?.message}>
                {(p) => (
                  <select {...p} {...register("annotations.exemption.kind")}>
                    <option value="">{t("common.choose")}</option>
                    {EXEMPTION_KINDS.map((k) => (
                      <option key={k} value={k}>
                        {t(`form.${k}`)}
                      </option>
                    ))}
                  </select>
                )}
              </Field>
              <Field label={t("form.exemptionText")} error={errors.annotations?.exemption?.text?.message}>
                {(p) => <input {...p} list="exemptions" {...register("annotations.exemption.text")} />}
              </Field>
            </fieldset>
          )}
        </section>

        <details className="card" open={errors.annotations ? true : undefined}>
          <summary>
            <h2>{t("form.annotations")}</h2>
          </summary>
          <div className="checks">
            <label>
              {reverseForced ? (
                <input key="forced" type="checkbox" checked disabled />
              ) : (
                <input key="free" type="checkbox" {...register("annotations.reverseCharge")} />
              )}
              {t("form.reverseCharge")}
              {reverseForced && ` (${t("form.reverseForced")})`}
            </label>
            {errors.annotations?.reverseCharge && (
              <span className="field-error">{errors.annotations.reverseCharge.message}</span>
            )}
            <label>
              <input type="checkbox" {...register("annotations.splitPayment")} />
              {t("form.splitPayment")}
            </label>
            <label>
              <input type="checkbox" {...register("annotations.cashMethod")} />
              {t("form.cashMethod")}
            </label>
            <label>
              <input type="checkbox" {...register("annotations.selfBilling")} />
              {t("form.selfBilling")}
            </label>
            {values.buyer.idType === "EU_VAT" && (
              <label>
                <input type="checkbox" {...register("annotations.triangular")} />
                {t("form.triangular")}
              </label>
            )}
          </div>
        </details>

        <section className="card form">
          <h2>{t("form.payment")}</h2>
          <div className="grid">
            <div>
              <Field label={t("form.dueDate")} error={errors.payment?.dueDate?.message}>
                {(p) => <input {...p} type="date" {...register("payment.dueDate")} />}
              </Field>
              <div className="quick">
                {[7, 14, 30].map((n) => (
                  <button
                    key={n}
                    type="button"
                    disabled={!values.issueDate}
                    onClick={() => setValue("payment.dueDate", addDays(values.issueDate, n))}
                  >
                    {t("form.days", { n })}
                  </button>
                ))}
              </div>
            </div>
            <Field label={t("form.method")} error={errors.payment?.method?.message}>
              {(p) => (
                <select {...p} {...register("payment.method")}>
                  <option value="">{t("form.none")}</option>
                  {dict.paymentMethods.map((m) => (
                    <option key={m.code} value={m.code}>
                      {m.label[lang]}
                    </option>
                  ))}
                </select>
              )}
            </Field>
            <Field label={t("party.iban")} error={errors.payment?.iban?.message} wide>
              {(p) => <input {...p} {...register("payment.iban")} />}
            </Field>
            <Field label={t("party.swift")} error={errors.payment?.swift?.message}>
              {(p) => <input {...p} {...register("payment.swift")} />}
            </Field>
            <Field label={t("party.bankName")} error={errors.payment?.bankName?.message}>
              {(p) => <input {...p} {...register("payment.bankName")} />}
            </Field>
          </div>
          <div className="checks">
            <label>
              <input type="checkbox" {...register("payment.paid")} />
              {t("form.paid")}
            </label>
          </div>
          {values.payment.paid && (
            <Field label={t("form.paidDate")} error={errors.payment?.paidDate?.message}>
              {(p) => <input {...p} type="date" {...register("payment.paidDate")} />}
            </Field>
          )}
        </section>

        <section className="card form" aria-live="polite">
          <h2>{t("form.summary")}</h2>
          <TotalsTable preview={preview} currency={values.currency} />
          {preview?.warnings.map((w) => (
            <p key={w} className="note">
              {w}
            </p>
          ))}
          {problems.length > 0 && (
            <div className="alert" role="alert">
              {problems.map((p) => (
                <p key={p}>{p}</p>
              ))}
            </div>
          )}
          <div className="actions">
            <button className="primary" disabled={busy}>
              {isSubmitting ? t("form.generating") : t("form.generate")}
            </button>
            {(!existing || existing.status === "DRAFT") && (
              <button type="button" disabled={busy} onClick={() => void send(getValues(), true)}>
                {t("form.saveDraft")}
              </button>
            )}
          </div>
        </section>
      </form>
    </main>
  );
}

function rateText(preview: Preview | undefined, t: ReturnType<typeof useT>): string | undefined {
  const r = preview?.rate;
  if (!r) return undefined;
  if (!r.table) return t("form.rateInfoManual", { rate: r.rate });
  const from = preview.rateReference;
  return [
    t("form.rateInfo", { rate: r.rate, table: r.table, date: formatDate(r.date ?? "") }),
    from && t(`form.rateFrom.${from.kind}`, { date: formatDate(from.date) }),
    r.provisional && t("form.rateProvisional"),
  ]
    .filter(Boolean)
    .join(" ");
}

function TotalsTable({ preview, currency }: { preview: Preview | undefined; currency: string }) {
  const t = useT();
  const lang = useLang();
  const totals = preview?.totals;
  if (!totals) return <p className="muted">{t("form.noTotals")}</p>;
  const money = (v: string) => formatAmount(v, currency, lang);
  return (
    <>
      <table className="totals">
        <thead>
          <tr>
            <th scope="col">{t("form.group")}</th>
            <th scope="col">{t("form.net")}</th>
            <th scope="col">{t("form.vat")}</th>
            <th scope="col">{t("form.gross")}</th>
          </tr>
        </thead>
        <tbody>
          {totals.groups.map((g) => (
            <tr key={g.rate}>
              <th scope="row">{g.rate}</th>
              <td>{money(g.net)}</td>
              <td>{money(g.vat)}</td>
              <td>{money(g.gross)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="total">
        <span>{t("form.total")}</span>
        <strong>{money(totals.gross)}</strong>
      </p>
      {totals.vatPln && (
        <p className="total muted">
          <span>{t("form.vatPln")}</span>
          <span>{formatAmount(totals.vatPln, "PLN", lang)}</span>
        </p>
      )}
      {totals.netPln && (
        <p className="total muted">
          <span>{t("form.netPln")}</span>
          <span>{formatAmount(totals.netPln, "PLN", lang)}</span>
        </p>
      )}
    </>
  );
}
