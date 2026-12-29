import { useState, type FormEvent } from "react";
import { api } from "../api";
import { useLang, useT } from "../i18n";
import type { Country, InvoiceView } from "../types";
import Field from "./Field";

type Props = {
  invoice: InvoiceView;
  languages: Country[];
  onChange: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Tworzenie i pobieranie wizualizacji PDF. */
export default function PdfPanel({ invoice, languages, onChange, onError }: Props) {
  const t = useT();
  const lang = useLang();
  const [busy, setBusy] = useState(false);
  // polski nabywca dostaje polski PDF, zagraniczny angielski
  const [language, setLanguage] = useState(invoice.invoice.buyer.idType === "PL_NIP" ? "pl" : "en");
  const [bilingual, setBilingual] = useState(false);
  const [includePolish, setIncludePolish] = useState(true);
  const [showPln, setShowPln] = useState(invoice.invoice.showPlnConversion);

  if (!invoice.outsideKsef && !invoice.ksefNumber) {
    return (
      <section className="card form">
        <h2>{t("pdf.title")}</h2>
        <p className="muted">{t("pdf.needNumber")}</p>
      </section>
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
        }),
      );
    } catch (err) {
      onError(err);
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="card form">
      <h2>{t("pdf.title")}</h2>
      {invoice.files.map((f) => (
        <a key={f.lang} className="button" href={f.url} download>
          {t("pdf.download", { language: name(f.lang) })}
        </a>
      ))}
      <form className="form" onSubmit={create}>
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
        <div className="checks">
          {language !== "pl" && (
            <>
              <label>
                <input type="checkbox" checked={bilingual} onChange={(e) => setBilingual(e.target.checked)} />
                {t("pdf.bilingual")}
              </label>
              <label>
                <input type="checkbox" checked={includePolish} onChange={(e) => setIncludePolish(e.target.checked)} />
                {t("pdf.includePolish")}
              </label>
            </>
          )}
          {foreign && (
            <label>
              <input type="checkbox" checked={showPln} onChange={(e) => setShowPln(e.target.checked)} />
              {t("pdf.showPln")}
            </label>
          )}
        </div>
        <div className="actions">
          <button className={invoice.files.length > 0 ? undefined : "primary"} disabled={busy}>
            {t(busy ? "pdf.creating" : invoice.files.length > 0 ? "pdf.recreate" : "pdf.create")}
          </button>
        </div>
      </form>
    </section>
  );
}
