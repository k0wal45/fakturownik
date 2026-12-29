import { useCallback, useState } from "react";
import { api } from "../api";
import { useLang, useT } from "../i18n";
import { formatDate } from "../lib/dates";
import { formatAmount } from "../lib/money";
import { navigate } from "../lib/route";
import { useLoad } from "../lib/useLoad";
import DuplicateButton from "../components/DuplicateButton";
import KsefPanel from "../components/KsefPanel";
import PdfPanel from "../components/PdfPanel";
import type { Dictionaries } from "../types";
import { StatusBadge } from "./Invoices";

/** notices: ostrzeżenia z wystawienia, których sama faktura już nie zawiera. */
type Props = { id: number; dict: Dictionaries; notices: string[]; onError: (e: unknown) => void };

export default function InvoiceDetail({ id, dict, notices, onError }: Props) {
  const t = useT();
  const lang = useLang();
  const load = useCallback(() => api.invoice(id), [id]);
  const { data: v, setData } = useLoad(load, onError);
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
          {!v.hasKsefXml && inv.saleDateMode === "PERIOD" && inv.periodFrom && inv.periodTo && (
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
        <div className="actions">
          {editable && (
            <a className="button" href={`#/invoices/${id}/edit`}>
              {t("common.edit")}
            </a>
          )}
          <DuplicateButton id={id} onError={onError} />
          {editable && (
            <button className="danger" disabled={busy} onClick={remove}>
              {t("common.delete")}
            </button>
          )}
        </div>
      </section>
      {[...new Set([...notices, ...v.warnings])].map((w) => (
        <p key={w} className="note">
          {w}
        </p>
      ))}
      {v.status !== "DRAFT" && (
        <section className="card form">
          <h2>{t("detail.file")}</h2>
          {v.outsideKsef && <p>{t("detail.outside")}</p>}
          {!v.outsideKsef && <p>{t(v.hasKsefXml ? "ksef.fromKsef" : "detail.send")}</p>}
          {!v.outsideKsef && !v.ksefNumber && (
            <>
              <div className="actions">
                {dict.pdfLanguages.map((l) => (
                  <a
                    key={l.code}
                    className="button"
                    href={`/api/invoices/${id}/preview/${l.code}`}
                    target="_blank"
                    rel="noreferrer"
                  >
                    {t("detail.preview", { language: l.label[lang] })}
                  </a>
                ))}
              </div>
              <p className="muted">{t("detail.previewHint")}</p>
            </>
          )}
          <a className="button primary" href={`/api/invoices/${id}/xml`} download>
            {t("detail.download")}
          </a>
          <p className="muted">
            {t("detail.hash")}: <code>{v.hash}</code>
          </p>
        </section>
      )}
      {v.status !== "DRAFT" && !v.outsideKsef && (
        <KsefPanel invoice={v} ksef={dict.ksef} onChange={setData} onError={onError} />
      )}
      {v.status !== "DRAFT" && (
        <PdfPanel invoice={v} languages={dict.pdfLanguages} onChange={setData} onError={onError} />
      )}
    </main>
  );
}
