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
    <main className="stack">
      <div className="title-row">
        <h1>{t("summary.title")}</h1>
        <a className="button" href={`/api/summary/csv?${new URLSearchParams({ month, lang })}`} download>
          {t("summary.csv")}
        </a>
      </div>
      <section className="card summary">
        <MonthNav month={month} onChange={setMonth} />
        <p className="muted">{t("summary.rule")}</p>
      </section>
      {data?.month === month ? <Report data={data} /> : <p className="muted">{t("app.loading")}</p>}
    </main>
  );
}

function Report({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const pln = (amount: string) => formatAmount(amount, "PLN", lang);
  return (
    <>
      <section className="card form">
        <h2>{t("summary.revenue")}</h2>
        {data.invoices.length === 0 ? (
          <p className="muted">{t("summary.noInvoices")}</p>
        ) : (
          <div className="table-scroll">
            <table className="totals report">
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
                    <td className="wrap">{v.buyer}</td>
                    <td>{formatDate(v.saleDate)}</td>
                    <td className="amount">{formatAmount(v.net, v.currency, lang)}</td>
                    <td className="amount">{lang === "pl" ? v.rate.replace(".", ",") : v.rate}</td>
                    <td className="amount">
                      {v.netPln === null ? <span className="field-error">{t("summary.noRate")}</span> : pln(v.netPln)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <p className="total">
          <span>{t("summary.revenueTotal")}</span>
          <strong>{pln(data.revenue)}</strong>
        </p>
        {data.missingRates > 0 && <p className="note">{t("summary.missingRates", { count: data.missingRates })}</p>}
      </section>

      <VatUe data={data} />

      <section className="card form">
        <h2>{t("summary.costs")}</h2>
        {data.costs.length === 0 && <p className="muted">{t("costs.empty")}</p>}
        <ul className="costs">
          {data.costs.map((c) => (
            <li key={c.category}>
              <span className="cost-main">{c.category}</span>
              <span className="cost-amount">{pln(c.total)}</span>
            </li>
          ))}
        </ul>
        <p className="total">
          <span>{t("summary.costsTotal")}</span>
          <strong>{pln(data.costsTotal)}</strong>
        </p>
      </section>

      <section className="card form">
        <h2>{t("summary.income")}</h2>
        <p className="total">
          <span>{t("summary.incomeFormula")}</span>
          <strong>{pln(data.income)}</strong>
        </p>
        <p className="muted">{t("summary.incomeNote")}</p>
        {data.sellerPaysVat && data.costs.length > 0 && <p className="note">{t("summary.vatPayerNote")}</p>}
      </section>
    </>
  );
}

function VatUe({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const [copied, setCopied] = useState("");
  const whole = new Intl.NumberFormat(lang === "en" ? "en-GB" : "pl-PL");
  return (
    <section className="card form">
      <h2>{t("summary.vatUe")}</h2>
      <p className="muted">{t("summary.vatUeHint")}</p>
      {data.vatUe.length === 0 ? (
        <p className="muted">{t("summary.vatUeEmpty")}</p>
      ) : (
        <>
          <div className="table-scroll">
            <table className="totals report">
              <thead>
                <tr>
                  <th scope="col">{t("summary.country")}</th>
                  <th scope="col">{t("summary.vatNumber")}</th>
                  <th scope="col">{t("summary.kind")}</th>
                  <th scope="col" className="amount">
                    {t("summary.fullPln")}
                  </th>
                  <td />
                </tr>
              </thead>
              <tbody>
                {data.vatUe.map((v) => {
                  // tabulatory: wklejone do arkusza trafiają do osobnych komórek
                  const row = [v.country, v.number, v.total].join("\t");
                  return (
                    <tr key={v.country + v.number + v.kind + v.triangular}>
                      <td>{v.country}</td>
                      <td>{v.number}</td>
                      <td>
                        {t(`summary.${v.kind}`)}
                        {v.triangular && ` (${t("summary.triangular")})`}
                      </td>
                      <td className="amount">{whole.format(Number(v.total))}</td>
                      <td>
                        <button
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
          <p>
            <strong>{t("summary.vatUeDeadline", { date: formatDate(data.vatUeDeadline) })}</strong>
          </p>
          <p className="ok" role="status">
            {copied && t("summary.copied")}
          </p>
        </>
      )}
      {data.vatUeMissing > 0 && <p className="note">{t("summary.vatUeMissing", { count: data.vatUeMissing })}</p>}
    </section>
  );
}
