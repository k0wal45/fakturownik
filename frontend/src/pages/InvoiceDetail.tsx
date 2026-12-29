import { useCallback, useState } from "react";
import { api } from "../api";
import { useLang, useT } from "../i18n";
import { formatDate } from "../lib/dates";
import { formatAmount } from "../lib/money";
import { navigate } from "../lib/route";
import { useLoad } from "../lib/useLoad";
import { StatusBadge } from "./Invoices";

type Props = { id: number; onError: (e: unknown) => void };

export default function InvoiceDetail({ id, onError }: Props) {
  const t = useT();
  const lang = useLang();
  const load = useCallback(() => api.invoice(id), [id]);
  const { data: v } = useLoad(load, onError);
  const [busy, setBusy] = useState(false);
  if (!v) return <p className="muted">{t("app.loading")}</p>;

  async function remove() {
    if (!confirm(t("detail.deleteConfirm", { number: v?.number ?? "" }))) return;
    setBusy(true);
    try {
      await api.deleteInvoice(id);
      navigate("invoices");
    } catch (e) {
      onError(e);
      setBusy(false);
    }
  }

  const inv = v.invoice;
  const editable = v.ksefNumber === "";
  return (
    <main className="stack">
      <a href="#/invoices">← {t("common.back")}</a>
      <div className="title-row">
        <h1>{t("detail.title", { number: v.number || t("invoices.noNumber") })}</h1>
        <StatusBadge invoice={v} />
      </div>
      <section className="card">
        <dl className="facts">
          <dt>{t("invoices.buyer")}</dt>
          <dd>{v.buyerName || "—"}</dd>
          <dt>{t("invoices.date")}</dt>
          <dd>{v.issueDate ? formatDate(v.issueDate) : "—"}</dd>
          {inv.saleDateMode === "PERIOD" && inv.periodFrom && inv.periodTo && (
            <>
              <dt>{t("detail.period")}</dt>
              <dd>
                {formatDate(inv.periodFrom)} – {formatDate(inv.periodTo)}
              </dd>
            </>
          )}
          {v.gross && (
            <>
              <dt>{t("invoices.gross")}</dt>
              <dd>
                <strong>{formatAmount(v.gross, v.currency, lang)}</strong>
              </dd>
            </>
          )}
        </dl>
        {editable && (
          <div className="actions">
            <a className="button" href={`#/invoices/${id}/edit`}>
              {t("common.edit")}
            </a>
            <button className="danger" disabled={busy} onClick={remove}>
              {t("common.delete")}
            </button>
          </div>
        )}
      </section>
      {v.status !== "DRAFT" && (
        <section className="card form">
          <h2>{t("detail.file")}</h2>
          <p>{t(v.outsideKsef ? "detail.outside" : "detail.send")}</p>
          <a className="button primary" href={`/api/invoices/${id}/xml`} download>
            {t("detail.download")}
          </a>
          <p className="muted">
            {t("detail.hash")}: <code>{v.hash}</code>
          </p>
        </section>
      )}
    </main>
  );
}
