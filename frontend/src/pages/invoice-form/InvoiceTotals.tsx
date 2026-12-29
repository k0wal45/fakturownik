import { useLang, useT } from "../../i18n";
import { formatAmount, formatNumber } from "../../lib/money";
import type { Preview } from "../../types";
import { Table, Text } from "../../ui";
import styles from "./InvoiceTotals.module.css";

type Props = { totals: Preview["totals"] | undefined; currency: string };

/** Kwoty według stawek i razem, a dla obcej waluty także w złotych. */
export default function InvoiceTotals({ totals, currency }: Props) {
  const t = useT();
  const lang = useLang();
  if (!totals) {
    return (
      <Text as="p" color="muted">
        {t("form.noTotals")}
      </Text>
    );
  }
  return (
    <>
      <Table.Root className={styles.table}>
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeaderCell>{t("form.group")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell>{t("form.netShort")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell>{t("form.vat")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell>{t("form.gross")}</Table.ColumnHeaderCell>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {totals.groups.map((g) => (
            <Table.Row key={g.rate}>
              <Table.RowHeaderCell>{g.rate}</Table.RowHeaderCell>
              <Table.Cell>{formatNumber(g.net, lang)}</Table.Cell>
              <Table.Cell>{formatNumber(g.vat, lang)}</Table.Cell>
              <Table.Cell>{formatNumber(g.gross, lang)}</Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
      </Table.Root>
      <p className={styles.total}>
        <span>{t("form.total")}</span> <strong>{formatAmount(totals.gross, currency, lang)}</strong>
      </p>
      {totals.vatPln && <InZloty label={t("form.vatPln")} amount={totals.vatPln} />}
      {totals.netPln && <InZloty label={t("form.netPln")} amount={totals.netPln} />}
    </>
  );
}

function InZloty({ label, amount }: { label: string; amount: string }) {
  const lang = useLang();
  return (
    <p className={styles.inZloty}>
      <Text color="muted">{label}</Text> <span>{formatAmount(amount, "PLN", lang)}</span>
    </p>
  );
}
