import ErrorMessage from "../../components/ErrorMessage";
import Warnings from "../../components/Warnings";
import { useT } from "../../i18n";
import type { Preview } from "../../types";
import { Button, Heading, Text } from "../../ui";
import InvoiceTotals from "./InvoiceTotals";

type Props = {
  preview: Preview | undefined;
  currency: string;
  /** Błędy, przez które faktury nie udało się zapisać. */
  problems: string[];
  busy: boolean;
  generating: boolean;
  /** Bez tej funkcji nie ma przycisku: wystawionej faktury nie da się cofnąć do wersji roboczej. */
  onSaveDraft?: () => void;
};

/** Kwoty, ostrzeżenia i przyciski formularza. Na szerokim ekranie stoi po prawej, na wąskim jest na końcu. */
export default function SummaryPanel({ preview, currency, problems, busy, generating, onSaveDraft }: Props) {
  const t = useT();
  return (
    <section className="summary" aria-live="polite">
      <div className="summary-body">
        <Heading as="h2">{t("form.summary")}</Heading>
        <InvoiceTotals totals={preview?.totals} currency={currency} />
      </div>
      <Warnings messages={preview?.warnings ?? []} />
      <ErrorMessage messages={problems} />
      <div className="summary-actions">
        <Button type="submit" variant="solid" disabled={busy}>
          {generating ? t("form.generating") : t("form.generate")}
        </Button>
        {onSaveDraft && (
          <Button disabled={busy} onClick={onSaveDraft}>
            {t("form.saveDraft")}
          </Button>
        )}
        <Text as="p" size="small" color="muted">
          {t("form.generateHint")}
        </Text>
      </div>
    </section>
  );
}
