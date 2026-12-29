import { useT } from "../i18n";
import type { InvoiceStatus, InvoiceSummary } from "../types";
import { cx } from "../ui/cx";
import styles from "./Stage.module.css";

/** Kolejne etapy faktury. */
export const STATUSES: InvoiceStatus[] = ["DRAFT", "XML_GENERATED", "KSEF_NUMBER_ADDED", "PDF_GENERATED"];

/** Cztery kwadraciki: wypełnione są ukończone etapy, a kreska oznacza pominięty etap KSeF. */
export function StageMarks({ status, outsideKsef }: Pick<InvoiceSummary, "status"> & { outsideKsef?: boolean }) {
  const reached = STATUSES.indexOf(status);
  return (
    <span className={styles.marks} aria-hidden="true">
      {STATUSES.map((s, i) => (
        <i
          key={s}
          className={cx(
            styles.mark,
            outsideKsef && s === "KSEF_NUMBER_ADDED" ? styles.skipped : i <= reached && styles.reached,
          )}
        />
      ))}
    </span>
  );
}

/** Etap faktury z nazwą statusu, np. „PDF gotowy, poza KSeF”. */
export default function Stage({ invoice, className }: { invoice: InvoiceSummary; className?: string }) {
  const t = useT();
  return (
    <span className={cx(styles.stage, className)}>
      <StageMarks status={invoice.status} outsideKsef={invoice.outsideKsef} />
      <span>
        {t(`status.${invoice.status}`)}
        {invoice.outsideKsef && `, ${t("status.outside")}`}
      </span>
    </span>
  );
}
