import { useT } from "../i18n";
import type { InvoiceStatus, InvoiceSummary } from "../types";

/** Kolejne etapy faktury. */
export const STATUSES: InvoiceStatus[] = ["DRAFT", "XML_GENERATED", "KSEF_NUMBER_ADDED", "PDF_GENERATED"];

/** Cztery kwadraciki: wypełnione są ukończone etapy, a kreska oznacza pominięty etap KSeF. */
export function StageMarks({ status, outsideKsef }: Pick<InvoiceSummary, "status"> & { outsideKsef?: boolean }) {
  const reached = STATUSES.indexOf(status);
  return (
    <span className="marks" aria-hidden="true">
      {STATUSES.map((s, i) => (
        <i
          key={s}
          className={outsideKsef && s === "KSEF_NUMBER_ADDED" ? "skipped" : i <= reached ? "reached" : undefined}
        />
      ))}
    </span>
  );
}

/** Etap faktury z nazwą statusu, np. „PDF gotowy, poza KSeF”. */
export default function Stage({ invoice }: { invoice: InvoiceSummary }) {
  const t = useT();
  return (
    <span className="stage">
      <StageMarks status={invoice.status} outsideKsef={invoice.outsideKsef} />
      <span>
        {t(`status.${invoice.status}`)}
        {invoice.outsideKsef && `, ${t("status.outside")}`}
      </span>
    </span>
  );
}
