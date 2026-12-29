import { useCallback, useState } from "react";
import { api } from "../api";
import DuplicateButton from "../components/DuplicateButton";
import KsefPanel from "../components/KsefPanel";
import PdfPanel from "../components/PdfPanel";
import Split from "../components/Split";
import Stage from "../components/Stage";
import { useConfirm } from "../components/useConfirm";
import { useLang, useT } from "../i18n";
import { formatDate } from "../lib/dates";
import { buyerId } from "../lib/invoice";
import { formatAmount } from "../lib/money";
import { navigate } from "../lib/route";
import { useLoad } from "../lib/useLoad";
import type { Dictionaries, InvoiceView } from "../types";

/** notices: ostrzeżenia z wystawienia, których sama faktura już nie zawiera. */
type Props = { id: number; dict: Dictionaries; notices: string[]; onError: (e: unknown) => void };

export default function InvoiceDetail({ id, dict, notices, onError }: Props) {
  const t = useT();
  const load = useCallback(() => api.invoice(id), [id]);
  const { data: v, setData } = useLoad(load, onError);
  const [busy, setBusy] = useState(false);
  const { ask, dialog } = useConfirm();
  if (!v) return <p className="muted">{t("app.loading")}</p>;

  const number = v.number || t("invoices.noNumber");
  const draft = v.status === "DRAFT";
  const editable = v.ksefNumber === "";

  async function remove() {
    const text = draft ? "detail.deleteDraftText" : v?.files.length ? "detail.deletePdfText" : "detail.deleteText";
    const confirmed = await ask({
      title: t("detail.deleteTitle", { number }),
      text: t(text),
      action: t("detail.deleteAction"),
    });
    if (!confirmed) return;
    setBusy(true);
    try {
      await api.deleteInvoice(id);
      navigate("invoices");
    } catch (e) {
      onError(e);
      setBusy(false);
    }
  }

  return (
    <>
      <a className="link" href="#/invoices">
        {t("common.back")}
      </a>
      <div className="title-row">
        <div className="title">
          <h1>{t("detail.title", { number })}</h1>
          <Stage invoice={v} />
        </div>
        <div className="actions">
          {editable && (
            <a className="button" href={`#/invoices/${id}/edit`}>
              {t("common.edit")}
            </a>
          )}
          <DuplicateButton id={id} onError={onError} />
          {editable && (
            <button type="button" className="danger" disabled={busy} onClick={remove}>
              {t("common.delete")}
            </button>
          )}
        </div>
      </div>
      <Facts invoice={v} />
      {[...new Set([...notices, ...v.warnings])].map((w) => (
        <p key={w} className="note">
          {w}
        </p>
      ))}
      {!draft && (
        <div className="sections">
          <XmlFile invoice={v} dict={dict} />
          {!v.outsideKsef && <KsefPanel invoice={v} ksef={dict.ksef} onChange={setData} onError={onError} />}
          <PdfPanel invoice={v} dict={dict} onChange={setData} onError={onError} />
        </div>
      )}
      {dialog}
    </>
  );
}

/** Pasek najważniejszych danych. Z pliku pobranego z KSeF znamy tylko nabywcę, datę i kwotę. */
function Facts({ invoice: v }: { invoice: InvoiceView }) {
  const t = useT();
  const lang = useLang();
  const inv = v.invoice;
  const period = !v.hasKsefXml && inv.saleDateMode === "PERIOD" && inv.periodFrom && inv.periodTo;
  return (
    <dl className="fields">
      <div className={`cell readonly ${period ? "span-4" : "span-6"}`}>
        <dt className="cell-label">{t("invoices.buyer")}</dt>
        <dd className="cell-value">{v.buyerName || "—"}</dd>
        {!v.hasKsefXml && <dd className="cell-note">{buyerId(inv.buyer)}</dd>}
      </div>
      <div className={`cell readonly half ${period ? "span-2" : "span-3"}`}>
        <dt className="cell-label">{t("invoices.date")}</dt>
        <dd className="cell-value">{v.issueDate ? formatDate(v.issueDate) : "—"}</dd>
      </div>
      {period && (
        <div className="cell readonly span-3">
          <dt className="cell-label">{t("detail.period")}</dt>
          <dd className="cell-value">
            {formatDate(inv.periodFrom)} – {formatDate(inv.periodTo)}
          </dd>
        </div>
      )}
      <div className={`cell readonly span-3 ${period ? "" : "half"}`}>
        <dt className="cell-label">{t("invoices.gross")}</dt>
        <dd className="cell-value sum">{v.gross ? formatAmount(v.gross, v.currency, lang) : "—"}</dd>
      </div>
    </dl>
  );
}

function XmlFile({ invoice: v, dict }: { invoice: InvoiceView; dict: Dictionaries }) {
  const t = useT();
  const lang = useLang();
  const about = v.outsideKsef ? "detail.outside" : v.hasKsefXml ? "ksef.fromKsef" : "detail.send";
  return (
    <Split title={t("detail.file")} text={t(about)}>
      <div className="actions">
        <a className="button" href={`/api/invoices/${v.id}/xml`} download>
          {t("detail.download")}
        </a>
        {!v.outsideKsef && !v.ksefNumber && (
          <div className="previews">
            <span className="muted">{t("detail.previews")}</span>
            {dict.pdfLanguages.map((l) => (
              <a
                key={l.code}
                className="link"
                href={`/api/invoices/${v.id}/preview/${l.code}`}
                target="_blank"
                rel="noreferrer"
                aria-label={t("detail.preview", { language: l.label[lang] })}
              >
                {l.label[lang]}
              </a>
            ))}
          </div>
        )}
      </div>
      {!v.outsideKsef && !v.ksefNumber && <p className="cell-note">{t("detail.previewHint")}</p>}
      <dl className="fields">
        <div className="cell readonly span-12">
          <dt className="cell-label">{t("detail.hash")}</dt>
          <dd className="cell-value">{v.hash}</dd>
        </div>
      </dl>
    </Split>
  );
}
