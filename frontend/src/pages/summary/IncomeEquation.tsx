import { useLang, useT } from "../../i18n";
import { formatAmount } from "../../lib/money";
import type { MonthSummary } from "../../types";
import { Heading, Text } from "../../ui";
import { cx } from "../../ui/cx";
import styles from "./IncomeEquation.module.css";

/** Przychód netto − koszty brutto = dochód. */
export default function IncomeEquation({ data }: { data: MonthSummary }) {
  const t = useT();
  return (
    <>
      <section className={styles.equation}>
        <Term
          label={t("summary.revenueNet")}
          amount={data.revenue}
          note={t("summary.invoiceCount", { count: data.invoices.length })}
        />
        <Operator>−</Operator>
        <Term
          label={t("summary.costsGross")}
          amount={data.costsTotal}
          note={t("summary.categoryCount", { count: data.costs.length })}
        />
        <Operator>=</Operator>
        <Term result label={t("summary.income")} amount={data.income} note={t("summary.incomeNote")} />
      </section>
      {data.sellerPaysVat && data.costs.length > 0 && (
        <Text as="p" size="medium" color="muted" className={styles.about}>
          {t("summary.vatPayerNote")}
        </Text>
      )}
    </>
  );
}

type TermProps = { label: string; amount: string; note: string; result?: boolean };

function Term({ label, amount, note, result }: TermProps) {
  const lang = useLang();
  return (
    <div className={cx(styles.term, result && styles.result)}>
      {result ? (
        <Heading as="h2" className={styles.label}>
          {label}
        </Heading>
      ) : (
        <span className={styles.label}>{label}</span>
      )}
      <strong>{formatAmount(amount, "PLN", lang)}</strong>
      <Text size="small" color="muted" className={styles.note}>
        {note}
      </Text>
    </div>
  );
}

function Operator({ children }: { children: string }) {
  return (
    <span className={styles.operator} aria-hidden="true">
      {children}
    </span>
  );
}
