import { useState } from "react";
import { api } from "../api";
import DuplicateButton from "../components/DuplicateButton";
import Field from "../components/Field";
import { SearchIcon } from "../components/icons";
import Stage, { StageMarks, STATUSES } from "../components/Stage";
import { useLang, useT, type MessageKey } from "../i18n";
import { formatDate } from "../lib/dates";
import { formatNumber } from "../lib/money";
import { useLoad } from "../lib/useLoad";
import type { InvoiceStatus, InvoiceSummary } from "../types";

/** "2026-12-31" → "2026-12"; wersja robocza może nie mieć daty. */
const monthOf = (v: InvoiceSummary) => v.issueDate.slice(0, 7);

/** Co zostało do zrobienia przy fakturze i na której stronie. */
function nextStep(v: InvoiceSummary): { label: MessageKey; href: string } | null {
  const page = `#/invoices/${v.id}`;
  switch (v.status) {
    case "DRAFT":
      return { label: "invoices.finish", href: `${page}/edit` };
    case "XML_GENERATED":
      return { label: v.outsideKsef ? "pdf.create" : "ksef.enter", href: page };
    case "KSEF_NUMBER_ADDED":
      return { label: "pdf.create", href: page };
    case "PDF_GENERATED":
      return null;
  }
}

export default function Invoices({ onError }: { onError: (e: unknown) => void }) {
  const t = useT();
  const { data: list } = useLoad(api.invoices, onError);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<InvoiceStatus | "">("");
  const [month, setMonth] = useState("");

  const months = [...new Set(list?.map(monthOf))].filter(Boolean); // lista jest od najnowszych
  const wanted = query.trim().toLowerCase();
  const found = (list ?? []).filter(
    (v) =>
      (!month || monthOf(v) === month) &&
      [v.number, v.buyerName, v.ksefNumber].some((text) => text.toLowerCase().includes(wanted)),
  );
  const withStatus = (s: InvoiceStatus | "") => (s ? found.filter((v) => v.status === s) : found);
  const shown = withStatus(status);

  return (
    <>
      <div className="title-row">
        <h1>{t("invoices.title")}</h1>
        <a className="button primary" href="#/invoices/new">
          {t("invoices.new")}
        </a>
      </div>
      {!list && <p className="muted">{t("app.loading")}</p>}
      {list?.length === 0 && (
        <div className="empty">
          <strong>{t("invoices.empty")}</strong>
          <p>{t("invoices.emptyHint")}</p>
          <div className="actions">
            <a className="button primary" href="#/seller">
              {t("invoices.fillSeller")}
            </a>
            <a className="button" href="#/invoices/new">
              {t("invoices.new")}
            </a>
          </div>
        </div>
      )}
      {list && list.length > 0 && (
        <>
          <div className="filters">
            <div className="tiles" role="group" aria-label={t("invoices.status")}>
              {(["", ...STATUSES] as const).map((s) => (
                <button key={s} type="button" className="tile" aria-pressed={status === s} onClick={() => setStatus(s)}>
                  <span className="tile-count">{withStatus(s).length}</span>{" "}
                  <span className="tile-name">
                    {s && <StageMarks status={s} />}
                    <span>{t(s ? `status.${s}` : "invoices.all")}</span>
                  </span>
                </button>
              ))}
            </div>
            <Field label={t("invoices.search")}>
              {(c) => (
                <span className="with-icon">
                  <input {...c} type="search" value={query} onChange={(e) => setQuery(e.target.value)} />
                  <SearchIcon />
                </span>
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
          {shown.length > 0 ? (
            <InvoiceTable invoices={shown} onError={onError} />
          ) : (
            <div className="empty">
              <strong>{t("invoices.nothing")}</strong>
              <button
                type="button"
                onClick={() => {
                  setQuery("");
                  setMonth("");
                  setStatus("");
                }}
              >
                {t("invoices.clear")}
              </button>
            </div>
          )}
          <p className="count" role="status">
            {t("invoices.shown", { shown: shown.length, all: list.length })}
          </p>
        </>
      )}
    </>
  );
}

/** Role są wpisane wprost, bo na telefonie wiersze mają inny display i przestałyby być tabelą. */
function InvoiceTable({ invoices, onError }: { invoices: InvoiceSummary[]; onError: (e: unknown) => void }) {
  const t = useT();
  const lang = useLang();
  return (
    <table className="cards invoices" role="table">
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">{t("invoices.number")}</th>
          <th role="columnheader">{t("invoices.date")}</th>
          <th role="columnheader">{t("invoices.buyer")}</th>
          <th role="columnheader">{t("invoices.status")}</th>
          <th role="columnheader">{t("invoices.next")}</th>
          <th role="columnheader" className="amount">
            {t("invoices.gross")}
          </th>
          <th role="columnheader" className="amount">
            <span className="visually-hidden">{t("common.actions")}</span>
          </th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        {invoices.map((v) => {
          const number = v.number || t("invoices.noNumber");
          const next = nextStep(v);
          return (
            <tr key={v.id} role="row">
              <th role="rowheader">
                <a href={`#/invoices/${v.id}`}>{number}</a>
              </th>
              <td role="cell" className="date">
                {v.issueDate && formatDate(v.issueDate)}
              </td>
              <td role="cell" className="buyer">
                {v.buyerName}
              </td>
              <td role="cell" className="status">
                <Stage invoice={v} />
              </td>
              <td role="cell" className="next">
                {next && (
                  <a className="step" href={next.href} aria-label={`${t(next.label)}: ${number}`}>
                    {t(next.label)}
                  </a>
                )}
              </td>
              <td role="cell" className="amount">
                {v.gross && (
                  <>
                    <strong>{formatNumber(v.gross, lang)}</strong> <span className="currency">{v.currency}</span>
                  </>
                )}
              </td>
              <td role="cell" className="amount row-actions">
                <DuplicateButton className="small quiet" id={v.id} onError={onError} />
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}
