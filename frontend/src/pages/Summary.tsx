import { useCallback, useState } from "react";
import { api } from "../api";
import MonthNav from "../components/MonthNav";
import { useLang, useT } from "../i18n";
import { copyText } from "../lib/clipboard";
import { formatDate, todayISO } from "../lib/dates";
import { formatAmount } from "../lib/money";
import { useLoad } from "../lib/useLoad";
import type { MonthSummary } from "../types";

type Props = { onError: (e: unknown) => void; onLoaded: () => void };

export default function Summary({ onError, onLoaded }: Props) {
  const t = useT();
  const lang = useLang();
  const [month, setMonth] = useState(() => todayISO().slice(0, 7));
  const load = useCallback(async () => {
    const report = await api.summary(month);
    onLoaded();
    return report;
  }, [month, onLoaded]);
  const { data } = useLoad(load, onError);

  return (
    <>
      <div className="title-row">
        <h1>{t("summary.title")}</h1>
        <div className="actions">
          <MonthNav month={month} onChange={setMonth} />
          <a className="button" href={`/api/summary/csv?${new URLSearchParams({ month, lang })}`} download>
            {t("summary.csv")}
          </a>
        </div>
      </div>
      {data?.month === month ? <Report data={data} /> : <p className="muted">{t("app.loading")}</p>}
    </>
  );
}

function Report({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const pln = (amount: string) => formatAmount(amount, "PLN", lang);
  return (
    <>
      <section className="equation">
        <div className="term">
          <span>{t("summary.revenueNet")}</span>
          <strong>{pln(data.revenue)}</strong>
          <span className="cell-note">{t("summary.invoiceCount", { count: data.invoices.length })}</span>
        </div>
        <span className="operator" aria-hidden="true">
          −
        </span>
        <div className="term">
          <span>{t("summary.costsGross")}</span>
          <strong>{pln(data.costsTotal)}</strong>
          <span className="cell-note">{t("summary.categoryCount", { count: data.costs.length })}</span>
        </div>
        <span className="operator" aria-hidden="true">
          =
        </span>
        <div className="term result">
          <h2>{t("summary.income")}</h2>
          <strong>{pln(data.income)}</strong>
          <span className="cell-note">{t("summary.incomeNote")}</span>
        </div>
      </section>
      {data.sellerPaysVat && data.costs.length > 0 && <p className="hint">{t("summary.vatPayerNote")}</p>}

      <div className="reports">
        <section className="block">
          <h2>{t("summary.revenue")}</h2>
          <p className="hint">{t("summary.rule")}</p>
          {data.missingRates > 0 && <p className="note">{t("summary.missingRates", { count: data.missingRates })}</p>}
          {data.invoices.length === 0 ? <p>{t("summary.noInvoices")}</p> : <Revenue data={data} />}
        </section>
        <div className="report-pair">
          <VatUe data={data} />
          <section className="block">
            <h2>{t("summary.costs")}</h2>
            {data.costs.length === 0 ? <p>{t("costs.empty")}</p> : <CostShares data={data} />}
          </section>
        </div>
      </div>
    </>
  );
}

function Revenue({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const pln = (amount: string) => formatAmount(amount, "PLN", lang);
  // tabIndex: bez niego klawiaturą nie dałoby się przewinąć tabeli
  return (
    <div className="table-scroll" role="region" aria-label={t("summary.revenue")} tabIndex={0}>
      <table className="revenue">
        <thead>
          <tr>
            <th scope="col">{t("invoices.number")}</th>
            <th scope="col">{t("invoices.buyer")}</th>
            <th scope="col">{t("summary.saleDate")}</th>
            <th scope="col" className="amount">
              {t("summary.net")}
            </th>
            <th scope="col" className="amount">
              {t("summary.rate")}
            </th>
            <th scope="col" className="amount">
              {t("summary.netPln")}
            </th>
          </tr>
        </thead>
        <tbody>
          {data.invoices.map((v) => (
            <tr key={v.id}>
              <th scope="row">
                <a href={`#/invoices/${v.id}`}>{v.number}</a>
              </th>
              <td>{v.buyer}</td>
              <td className="muted">{formatDate(v.saleDate)}</td>
              <td className="amount">{formatAmount(v.net, v.currency, lang)}</td>
              <td className="amount muted">{lang === "pl" ? v.rate.replace(".", ",") : v.rate}</td>
              <td className="amount">
                {v.netPln === null ? (
                  <span className="cell-error">{t("summary.noRate")}</span>
                ) : (
                  <strong>{pln(v.netPln)}</strong>
                )}
              </td>
            </tr>
          ))}
        </tbody>
        <tfoot>
          <tr>
            <th scope="row" colSpan={5}>
              {t("summary.revenueTotal")}
            </th>
            <td className="amount">{pln(data.revenue)}</td>
          </tr>
        </tfoot>
      </table>
    </div>
  );
}

/** Koszty według kategorii. Pasek pokazuje kwotę względem największej kategorii. */
function CostShares({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const pln = (amount: string) => formatAmount(amount, "PLN", lang);
  const largest = Math.max(...data.costs.map((c) => Number(c.total)));
  return (
    <table className="cost-shares">
      <thead>
        <tr>
          <th scope="col">{t("costs.category")}</th>
          <th scope="col">{t("summary.share")}</th>
          <th scope="col" className="amount">
            {t("form.gross")}
          </th>
        </tr>
      </thead>
      <tbody>
        {data.costs.map((c) => (
          <tr key={c.category}>
            <th scope="row">{c.category}</th>
            <td>
              <svg className="bar" aria-hidden="true">
                <rect width={`${(Number(c.total) / largest) * 100}%`} height="100%" />
              </svg>
            </td>
            <td className="amount">
              <strong>{pln(c.total)}</strong>
            </td>
          </tr>
        ))}
      </tbody>
      <tfoot>
        <tr>
          <th scope="row" colSpan={2}>
            {t("summary.costsTotal")}
          </th>
          <td className="amount">{pln(data.costsTotal)}</td>
        </tr>
      </tfoot>
    </table>
  );
}

function VatUe({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const [copied, setCopied] = useState("");
  const whole = new Intl.NumberFormat(lang === "en" ? "en-GB" : "pl-PL", { useGrouping: "always" });
  return (
    <section className="block">
      <div className="block-head">
        <h2>{t("summary.vatUe")}</h2>
        {data.vatUe.length > 0 && (
          <strong>{t("summary.vatUeDeadline", { date: formatDate(data.vatUeDeadline) })}</strong>
        )}
      </div>
      <p className="hint">{t("summary.vatUeHint")}</p>
      {data.vatUeMissing > 0 && <p className="note">{t("summary.vatUeMissing", { count: data.vatUeMissing })}</p>}
      {data.vatUe.length === 0 ? (
        <p>{t("summary.vatUeEmpty")}</p>
      ) : (
        <>
          <div className="table-scroll">
            <table className="vat-ue">
              <thead>
                <tr>
                  <th scope="col">{t("summary.country")}</th>
                  <th scope="col">{t("summary.vatNumber")}</th>
                  <th scope="col">{t("summary.kind")}</th>
                  <th scope="col" className="amount">
                    {t("summary.fullPln")}
                  </th>
                  <th scope="col">
                    <span className="visually-hidden">{t("common.actions")}</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {data.vatUe.map((v) => {
                  // tabulatory: wklejone do arkusza trafiają do osobnych komórek
                  const row = [v.country, v.number, v.total].join("\t");
                  return (
                    <tr key={v.country + v.number + v.kind + v.triangular}>
                      <th scope="row">{v.country}</th>
                      <td>{v.number}</td>
                      <td>
                        {t(`summary.${v.kind}`)}
                        {v.triangular && ` (${t("summary.triangular")})`}
                      </td>
                      <td className="amount">
                        <strong>{whole.format(Number(v.total))}</strong>
                      </td>
                      <td className="row-actions">
                        <button
                          type="button"
                          className="small"
                          aria-label={t("summary.copyRow", { number: v.country + v.number })}
                          onClick={async () => setCopied((await copyText(row)) ? row : "")}
                        >
                          {t("summary.copy")}
                        </button>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <p className="status" role="status">
            {copied && t("summary.copied")}
          </p>
        </>
      )}
    </section>
  );
}
