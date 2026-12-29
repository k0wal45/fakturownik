import { useState } from "react";
import { api } from "../api";
import DuplicateButton from "../components/DuplicateButton";
import Field from "../components/Field";
import { useLang, useT } from "../i18n";
import { formatDate } from "../lib/dates";
import { formatAmount } from "../lib/money";
import { useLoad } from "../lib/useLoad";
import type { InvoiceStatus, InvoiceSummary } from "../types";

export function StatusBadge({ invoice }: { invoice: InvoiceSummary }) {
  const t = useT();
  return (
    <>
      <span className={`badge ${invoice.status.toLowerCase()}`}>{t(`status.${invoice.status}`)}</span>
      {invoice.outsideKsef && <span className="badge">{t("status.outside")}</span>}
    </>
  );
}

const STATUSES: InvoiceStatus[] = ["DRAFT", "XML_GENERATED", "KSEF_NUMBER_ADDED", "PDF_GENERATED"];

/** "2026-12-31" → "2026-12"; wersja robocza może nie mieć daty. */
const monthOf = (v: InvoiceSummary) => v.issueDate.slice(0, 7);

export default function Invoices({ onError }: { onError: (e: unknown) => void }) {
  const t = useT();
  const lang = useLang();
  const { data: list } = useLoad(api.invoices, onError);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("");
  const [month, setMonth] = useState("");

  const months = [...new Set(list?.map(monthOf))].filter(Boolean); // lista jest od najnowszych
  const wanted = query.trim().toLowerCase();
  const shown = list?.filter(
    (v) =>
      (!status || v.status === status) &&
      (!month || monthOf(v) === month) &&
      [v.number, v.buyerName, v.ksefNumber].some((text) => text.toLowerCase().includes(wanted)),
  );

  return (
    <main className="stack">
      <div className="title-row">
        <h1>{t("invoices.title")}</h1>
        <a className="button primary" href="#/invoices/new">
          {t("invoices.new")}
        </a>
      </div>
      <section className="card">
        {list?.length === 0 && <p className="muted">{t("invoices.empty")}</p>}
        {list && list.length > 0 && (
          <div className="filters">
            <Field label={t("invoices.search")}>
              {(c) => <input {...c} type="search" value={query} onChange={(e) => setQuery(e.target.value)} />}
            </Field>
            <Field label={t("invoices.status")}>
              {(c) => (
                <select {...c} value={status} onChange={(e) => setStatus(e.target.value)}>
                  <option value="">{t("invoices.all")}</option>
                  {STATUSES.map((s) => (
                    <option key={s} value={s}>
                      {t(`status.${s}`)}
                    </option>
                  ))}
                </select>
              )}
            </Field>
            <Field label={t("invoices.month")}>
              {(c) => (
                <select {...c} value={month} onChange={(e) => setMonth(e.target.value)}>
                  <option value="">{t("invoices.all")}</option>
                  {months.map((m) => (
                    <option key={m} value={m}>
                      {m.split("-").reverse().join(".")}
                    </option>
                  ))}
                </select>
              )}
            </Field>
          </div>
        )}
        {list && list.length > 0 && shown?.length === 0 && <p className="muted">{t("invoices.nothing")}</p>}
        <ul className="costs">
          {shown?.map((v) => (
            <li key={v.id}>
              <div className="cost-main">
                <a className="cost-desc" href={`#/invoices/${v.id}`}>
                  {v.number || t("invoices.noNumber")}
                </a>
                <span className="cost-meta">
                  {[v.issueDate && formatDate(v.issueDate), v.buyerName].filter(Boolean).join(" · ")}
                </span>
              </div>
              <StatusBadge invoice={v} />
              {v.gross && <span className="cost-amount">{formatAmount(v.gross, v.currency, lang)}</span>}
              <DuplicateButton id={v.id} onError={onError} />
            </li>
          ))}
        </ul>
      </section>
    </main>
  );
}
