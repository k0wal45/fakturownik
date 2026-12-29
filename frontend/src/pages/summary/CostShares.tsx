import { useLang, useT } from "../../i18n";
import { formatAmount } from "../../lib/money";
import type { MonthSummary } from "../../types";
import { Section, Table } from "../../ui";
import styles from "./CostShares.module.css";

/** Koszty według kategorii. Pasek pokazuje kwotę względem największej kategorii. */
export default function CostShares({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const pln = (amount: string) => formatAmount(amount, "PLN", lang);
  const largest = Math.max(...data.costs.map((c) => Number(c.total)));
  return (
    <Section title={t("summary.costs")}>
      {data.costs.length === 0 ? (
        <p>{t("costs.empty")}</p>
      ) : (
        <Table.Root className={styles.table}>
          <Table.Header>
            <Table.Row>
              <Table.ColumnHeaderCell>{t("costs.category")}</Table.ColumnHeaderCell>
              <Table.ColumnHeaderCell>{t("summary.share")}</Table.ColumnHeaderCell>
              <Table.ColumnHeaderCell justify="end">{t("form.gross")}</Table.ColumnHeaderCell>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {data.costs.map((c) => (
              <Table.Row key={c.category}>
                <Table.RowHeaderCell>{c.category}</Table.RowHeaderCell>
                <Table.Cell>
                  <svg className={styles.bar} aria-hidden="true">
                    <rect width={`${(Number(c.total) / largest) * 100}%`} height="100%" />
                  </svg>
                </Table.Cell>
                <Table.Cell justify="end">
                  <strong>{pln(c.total)}</strong>
                </Table.Cell>
              </Table.Row>
            ))}
          </Table.Body>
          <Table.Footer>
            <Table.Row>
              <Table.RowHeaderCell colSpan={2}>{t("summary.costsTotal")}</Table.RowHeaderCell>
              <Table.Cell justify="end">{pln(data.costsTotal)}</Table.Cell>
            </Table.Row>
          </Table.Footer>
        </Table.Root>
      )}
    </Section>
  );
}
