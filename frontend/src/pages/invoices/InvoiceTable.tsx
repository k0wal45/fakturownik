import DuplicateButton from "../../components/DuplicateButton";
import Stage from "../../components/Stage";
import { useLang, useT, type MessageKey } from "../../i18n";
import { formatDate } from "../../lib/dates";
import { formatNumber } from "../../lib/money";
import type { InvoiceSummary } from "../../types";
import { Link, Table, VisuallyHidden } from "../../ui";
import styles from "./InvoiceTable.module.css";

type RowProps = { invoice: InvoiceSummary; onError: (e: unknown) => void };

export default function InvoiceTable({
  invoices,
  onError,
}: { invoices: InvoiceSummary[] } & Pick<RowProps, "onError">) {
  const t = useT();
  return (
    <Table.Root cards className={styles.table}>
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeaderCell>{t("invoices.number")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("invoices.date")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("invoices.buyer")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("invoices.status")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("invoices.next")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell justify="end">{t("invoices.gross")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell justify="end">
            <VisuallyHidden>{t("common.actions")}</VisuallyHidden>
          </Table.ColumnHeaderCell>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {invoices.map((v) => (
          <InvoiceRow key={v.id} invoice={v} onError={onError} />
        ))}
      </Table.Body>
    </Table.Root>
  );
}

function InvoiceRow({ invoice: v, onError }: RowProps) {
  const t = useT();
  const lang = useLang();
  const number = v.number || t("invoices.noNumber");
  const next = nextStep(v);
  return (
    <Table.Row>
      <Table.RowHeaderCell>
        <Link href={`#/invoices/${v.id}`} className={styles.number}>
          {number}
        </Link>
      </Table.RowHeaderCell>
      <Table.Cell className={styles.date}>{v.issueDate && formatDate(v.issueDate)}</Table.Cell>
      <Table.Cell className={styles.buyer}>{v.buyerName}</Table.Cell>
      <Table.Cell className={styles.status}>
        <Stage invoice={v} className={styles.stage} />
      </Table.Cell>
      <Table.Cell className={styles.next}>
        {next && (
          <Link standalone weight="bold" href={next.href} aria-label={`${t(next.label)}: ${number}`}>
            {t(next.label)}
          </Link>
        )}
      </Table.Cell>
      <Table.Cell justify="end">
        {v.gross && (
          <>
            <strong>{formatNumber(v.gross, lang)}</strong> <span className={styles.currency}>{v.currency}</span>
          </>
        )}
      </Table.Cell>
      <Table.ActionsCell className={styles.actions}>
        <DuplicateButton variant="quiet" size="small" id={v.id} onError={onError} />
      </Table.ActionsCell>
    </Table.Row>
  );
}

/** Co zostało do zrobienia przy fakturze i na której stronie. */
function nextStep(v: InvoiceSummary): { label: MessageKey; href: string } | null {
  const page = `#/invoices/${v.id}`;
  switch (v.status) {
    case "DRAFT":
      return { label: "invoices.finish", href: `${page}/edit` };
    case "XML_GENERATED":
      return { label: v.outsideKsef ? "pdf.create" : "ksef.enter", href: page };
    case "KSEF_NUMBER_ADDED":
      return { label: "pdf.create", href: page };
    case "PDF_GENERATED":
      return null;
  }
}
