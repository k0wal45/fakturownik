import { api } from "../api";
import { useLang, useT } from "../i18n";
import { formatDate } from "../lib/dates";
import { formatAmount } from "../lib/money";
import { useLoad } from "../lib/useLoad";
import type { InvoiceSummary } from "../types";

export function StatusBadge({ invoice }: { invoice: InvoiceSummary }) {
  const t = useT();
  return (
    <>
      <span className={`badge ${invoice.status.toLowerCase()}`}>{t(`status.${invoice.status}`)}</span>
      {invoice.outsideKsef && <span className="badge">{t("status.outside")}</span>}
    </>
  );
}

export default function Invoices({ onError }: { onError: (e: unknown) => void }) {
  const t = useT();
  const lang = useLang();
  const { data: list } = useLoad(api.invoices, onError);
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
        <ul className="costs">
          {list?.map((v) => (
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
            </li>
          ))}
        </ul>
      </section>
    </main>
  );
}
