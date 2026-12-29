import { useLang, useT } from "../../i18n";
import { formatDate } from "../../lib/dates";
import { formatAmount } from "../../lib/money";
import type { MonthSummary } from "../../types";
import { Callout, Link, Section, Table, Text } from "../../ui";
import styles from "./RevenueSection.module.css";

export default function RevenueSection({ data }: { data: MonthSummary }) {
  const t = useT();
  return (
    <Section title={t("summary.revenue")}>
      <Text as="p" size="medium" color="muted">
        {t("summary.rule")}
      </Text>
      {data.missingRates > 0 && (
        <Callout color="warning">{t("summary.missingRates", { count: data.missingRates })}</Callout>
      )}
      {data.invoices.length === 0 ? <p>{t("summary.noInvoices")}</p> : <RevenueTable data={data} />}
    </Section>
  );
}

function RevenueTable({ data }: { data: MonthSummary }) {
  const t = useT();
  const lang = useLang();
  const pln = (amount: string) => formatAmount(amount, "PLN", lang);
  return (
    <Table.ScrollArea label={t("summary.revenue")}>
      <Table.Root className={styles.table}>
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeaderCell>{t("invoices.number")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell>{t("invoices.buyer")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell>{t("summary.saleDate")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell justify="end">{t("summary.net")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell justify="end">{t("summary.rate")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell justify="end">{t("summary.netPln")}</Table.ColumnHeaderCell>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {data.invoices.map((v) => (
            <Table.Row key={v.id}>
              <Table.RowHeaderCell>
                <Link href={`#/invoices/${v.id}`} className={styles.number}>
                  {v.number}
                </Link>
              </Table.RowHeaderCell>
              <Table.Cell>{v.buyer}</Table.Cell>
              <Table.Cell>
                <Text color="muted">{formatDate(v.saleDate)}</Text>
              </Table.Cell>
              <Table.Cell justify="end">{formatAmount(v.net, v.currency, lang)}</Table.Cell>
              <Table.Cell justify="end">
                <Text color="muted">{lang === "pl" ? v.rate.replace(".", ",") : v.rate}</Text>
              </Table.Cell>
              <Table.Cell justify="end">
                {v.netPln === null ? (
                  <Text size="medium" color="danger">
                    {t("summary.noRate")}
                  </Text>
                ) : (
                  <strong>{pln(v.netPln)}</strong>
                )}
              </Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
        <Table.Footer>
          <Table.Row>
            <Table.RowHeaderCell colSpan={5}>{t("summary.revenueTotal")}</Table.RowHeaderCell>
            <Table.Cell justify="end">{pln(data.revenue)}</Table.Cell>
          </Table.Row>
        </Table.Footer>
      </Table.Root>
    </Table.ScrollArea>
  );
}
