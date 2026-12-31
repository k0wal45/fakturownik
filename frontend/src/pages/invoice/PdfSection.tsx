import { useState, type FormEvent } from "react";
import { api } from "../../api";
import CodeOptions from "../../components/CodeOptions";
import OutsideKsefWarning from "../../components/OutsideKsefWarning";
import { useLang, useT } from "../../i18n";
import type { Dictionaries, InvoiceView } from "../../types";
import { Button, CheckboxField, Field, Fields, Flex, Select, SplitSection, Text } from "../../ui";

type Props = {
  invoice: InvoiceView;
  dict: Dictionaries;
  onChange: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Tworzenie i pobieranie PDF dla nabywcy. Faktura wysyłana do KSeF musi mieć już numer. */
export default function PdfSection(props: Props) {
  const t = useT();
  const { outsideKsef, ksefNumber } = props.invoice;
  if (!outsideKsef && !ksefNumber) {
    return (
      <SplitSection title={t("pdf.title")}>
        <Text as="p" color="muted">
          {t("pdf.needNumber")}
        </Text>
      </SplitSection>
    );
  }
  return (
    <SplitSection title={t("pdf.title")} text={outsideKsef ? undefined : t("pdf.about")}>
      <PdfForm {...props} />
    </SplitSection>
  );
}

function PdfForm({ invoice, dict, onChange, onError }: Props) {
  const languages = dict.pdfLanguages;
  const t = useT();
  const lang = useLang();
  const [busy, setBusy] = useState(false);
  // polski nabywca dostaje polski PDF, zagraniczny angielski
  const [language, setLanguage] = useState(invoice.invoice.buyer.idType === "PL_NIP" ? "pl" : "en");
  const [bilingual, setBilingual] = useState(false);
  const [includePolish, setIncludePolish] = useState(true);
  const [plnMain, setPlnMain] = useState(invoice.plnConversion.main);
  const [plnPolish, setPlnPolish] = useState(invoice.plnConversion.polish);
  const [confirmed, setConfirmed] = useState(false);
  const needsKsef = invoice.outsideKsef && invoice.issueDate >= dict.ksef.onlyFrom;
  const foreign = invoice.currency !== "PLN";

  /** "en-pl" → "angielski + polski" */
  const name = (code: string) =>
    code
      .split("-")
      .map((c) => languages.find((l) => l.code === c)?.label[lang] ?? c)
      .join(" + ");

  // pliki, które powstaną, i przeliczenie na złote w każdym z nich
  const files: { code: string; showPln: boolean; setShowPln: (on: boolean) => void }[] = [];
  if (language !== "pl") {
    files.push({ code: bilingual ? `${language}-pl` : language, showPln: plnMain, setShowPln: setPlnMain });
  }
  if (language === "pl" || includePolish) {
    files.push({ code: "pl", showPln: plnPolish, setShowPln: setPlnPolish });
  }

  async function create(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    try {
      onChange(
        await api.createPdf(invoice.id, {
          languages: [language],
          bilingual: bilingual && language !== "pl",
          includePolish,
          plnConversion: files.filter((f) => foreign && f.showPln).map((f) => f.code),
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
    <Flex asChild direction="column" gap={16}>
      <form onSubmit={create}>
        <Fields>
          <Field label={t("pdf.language")}>
            <Select value={language} onChange={(e) => setLanguage(e.target.value)}>
              <CodeOptions items={languages} />
            </Select>
          </Field>
          {language !== "pl" && (
            <>
              <CheckboxField
                label={t("pdf.bilingual")}
                span={6}
                checked={bilingual}
                onChange={(e) => setBilingual(e.target.checked)}
              />
              <CheckboxField
                label={t("pdf.includePolish")}
                span={6}
                checked={includePolish}
                onChange={(e) => setIncludePolish(e.target.checked)}
              />
            </>
          )}
          {foreign &&
            files.map((f) => (
              <CheckboxField
                key={f.code}
                label={files.length > 1 ? t("pdf.showPlnIn", { language: name(f.code) }) : t("pdf.showPln")}
                span={files.length > 1 ? 6 : undefined}
                checked={f.showPln}
                onChange={(e) => f.setShowPln(e.target.checked)}
              />
            ))}
        </Fields>
        {needsKsef && (
          <>
            <OutsideKsefWarning from={dict.ksef.onlyFrom} />
            <Fields>
              <CheckboxField
                label={t("outside.confirm")}
                checked={confirmed}
                onChange={(e) => setConfirmed(e.target.checked)}
              />
            </Fields>
          </>
        )}
        <Flex align="center" gap={8} wrap>
          <Button type="submit" variant="solid" disabled={busy || (needsKsef && !confirmed)}>
            {t(busy ? "pdf.creating" : invoice.files.length > 0 ? "pdf.recreate" : "pdf.create")}
          </Button>
          {invoice.files.map((f) => (
            <Button key={f.lang} asChild>
              <a href={f.url} download>
                {t("pdf.download", { language: name(f.lang) })}
              </a>
            </Button>
          ))}
        </Flex>
      </form>
    </Flex>
  );
}
