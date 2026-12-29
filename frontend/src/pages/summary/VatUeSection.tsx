import { useState } from "react";
import { useLang, useT } from "../../i18n";
import { copyText } from "../../lib/clipboard";
import { formatDate } from "../../lib/dates";
import type { MonthSummary } from "../../types";
import { Button, Callout, Section, Table, Text, VisuallyHidden } from "../../ui";
import styles from "./VatUeSection.module.css";

/** Dane do informacji podsumowującej VAT-UE. */
export default function VatUeSection({ data }: { data: MonthSummary }) {
  const t = useT();
  const deadline = t("summary.vatUeDeadline", { date: formatDate(data.vatUeDeadline) });
  return (
    <Section title={t("summary.vatUe")} aside={data.vatUe.length > 0 && <strong>{deadline}</strong>}>
      <Text as="p" size="medium" color="muted">
        {t("summary.vatUeHint")}
      </Text>
      {data.vatUeMissing > 0 && (
        <Callout color="warning">{t("summary.vatUeMissing", { count: data.vatUeMissing })}</Callout>
      )}
      {data.vatUe.length === 0 ? <p>{t("summary.vatUeEmpty")}</p> : <VatUeTable rows={data.vatUe} />}
    </Section>
  );
}

function VatUeTable({ rows }: { rows: MonthSummary["vatUe"] }) {
  const t = useT();
  const lang = useLang();
  const [copied, setCopied] = useState("");
  const whole = new Intl.NumberFormat(lang === "en" ? "en-GB" : "pl-PL", { useGrouping: "always" });
  return (
    <>
      <Table.ScrollArea>
        <Table.Root className={styles.table}>
          <Table.Header>
            <Table.Row>
              <Table.ColumnHeaderCell>{t("summary.country")}</Table.ColumnHeaderCell>
              <Table.ColumnHeaderCell>{t("summary.vatNumber")}</Table.ColumnHeaderCell>
              <Table.ColumnHeaderCell>{t("summary.kind")}</Table.ColumnHeaderCell>
              <Table.ColumnHeaderCell justify="end">{t("summary.fullPln")}</Table.ColumnHeaderCell>
              <Table.ColumnHeaderCell>
                <VisuallyHidden>{t("common.actions")}</VisuallyHidden>
              </Table.ColumnHeaderCell>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {rows.map((v) => {
              // tabulatory: wklejone do arkusza trafiają do osobnych komórek
              const row = [v.country, v.number, v.total].join("\t");
              return (
                <Table.Row key={v.country + v.number + v.kind + v.triangular}>
                  <Table.RowHeaderCell>{v.country}</Table.RowHeaderCell>
                  <Table.Cell>{v.number}</Table.Cell>
                  <Table.Cell>
                    {t(`summary.${v.kind}`)}
                    {v.triangular && ` (${t("summary.triangular")})`}
                  </Table.Cell>
                  <Table.Cell justify="end">
                    <strong>{whole.format(Number(v.total))}</strong>
                  </Table.Cell>
                  <Table.ActionsCell>
                    <Button
                      variant="ghost"
                      size="small"
                      aria-label={t("summary.copyRow", { number: v.country + v.number })}
                      onClick={async () => setCopied((await copyText(row)) ? row : "")}
                    >
                      {t("summary.copy")}
                    </Button>
                  </Table.ActionsCell>
                </Table.Row>
              );
            })}
          </Table.Body>
        </Table.Root>
      </Table.ScrollArea>
      <Text as="p" color="accent" weight="bold" role="status">
        {copied && t("summary.copied")}
      </Text>
    </>
  );
}
