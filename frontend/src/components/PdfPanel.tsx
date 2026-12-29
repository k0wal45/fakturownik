import { useState, type FormEvent } from "react";
import { api } from "../api";
import { useLang, useT } from "../i18n";
import type { Dictionaries, InvoiceView } from "../types";
import Field, { Check } from "./Field";
import OutsideKsefWarning from "./OutsideKsefWarning";
import Split from "./Split";

type Props = {
  invoice: InvoiceView;
  dict: Dictionaries;
  onChange: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Tworzenie i pobieranie wizualizacji PDF. */
export default function PdfPanel({ invoice, dict, onChange, onError }: Props) {
  const languages = dict.pdfLanguages;
  const t = useT();
  const lang = useLang();
  const [busy, setBusy] = useState(false);
  // polski nabywca dostaje polski PDF, zagraniczny angielski
  const [language, setLanguage] = useState(invoice.invoice.buyer.idType === "PL_NIP" ? "pl" : "en");
  const [bilingual, setBilingual] = useState(false);
  const [includePolish, setIncludePolish] = useState(true);
  const [showPln, setShowPln] = useState(invoice.invoice.showPlnConversion);
  const [confirmed, setConfirmed] = useState(false);
  const needsKsef = invoice.outsideKsef && invoice.issueDate >= dict.ksef.onlyFrom;

  if (!invoice.outsideKsef && !invoice.ksefNumber) {
    return (
      <Split title={t("pdf.title")}>
        <p className="muted">{t("pdf.needNumber")}</p>
      </Split>
    );
  }

  /** "en-pl" → "angielski + polski" */
  const name = (code: string) =>
    code
      .split("-")
      .map((c) => languages.find((l) => l.code === c)?.label[lang] ?? c)
      .join(" + ");
  const foreign = invoice.currency !== "PLN";

  async function create(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    try {
      onChange(
        await api.createPdf(invoice.id, {
          languages: [language],
          bilingual: bilingual && language !== "pl",
          includePolish,
          showPlnConversion: foreign && showPln,
          outsideConfirmed: needsKsef && confirmed,
        }),
      );
    } catch (err) {
      onError(err);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Split title={t("pdf.title")} text={invoice.outsideKsef ? undefined : t("pdf.about")}>
      <form className="pdf-form" onSubmit={create}>
        <div className="fields">
          <Field label={t("pdf.language")}>
            {(c) => (
              <select {...c} value={language} onChange={(e) => setLanguage(e.target.value)}>
                {languages.map((l) => (
                  <option key={l.code} value={l.code}>
                    {l.label[lang]}
                  </option>
                ))}
              </select>
            )}
          </Field>
          {language !== "pl" && (
            <>
              <Check
                label={t("pdf.bilingual")}
                span={6}
                checked={bilingual}
                onChange={(e) => setBilingual(e.target.checked)}
              />
              <Check
                label={t("pdf.includePolish")}
                span={6}
                checked={includePolish}
                onChange={(e) => setIncludePolish(e.target.checked)}
              />
            </>
          )}
          {foreign && (
            <Check label={t("pdf.showPln")} checked={showPln} onChange={(e) => setShowPln(e.target.checked)} />
          )}
        </div>
        {needsKsef && (
          <>
            <OutsideKsefWarning from={dict.ksef.onlyFrom} />
            <div className="fields">
              <Check
                label={t("outside.confirm")}
                checked={confirmed}
                onChange={(e) => setConfirmed(e.target.checked)}
              />
            </div>
          </>
        )}
        <div className="actions">
          <button className="primary" disabled={busy || (needsKsef && !confirmed)}>
            {t(busy ? "pdf.creating" : invoice.files.length > 0 ? "pdf.recreate" : "pdf.create")}
          </button>
          {invoice.files.map((f) => (
            <a key={f.lang} className="button" href={f.url} download>
              {t("pdf.download", { language: name(f.lang) })}
            </a>
          ))}
        </div>
      </form>
    </Split>
  );
}
