import type { ReactNode } from "react";
import { useLang, useT } from "../../i18n";
import { formatAmount } from "../../lib/money";
import type { MonthSummary } from "../../types";
import { Heading, Text } from "../../ui";
import { cx } from "../../ui/cx";

/** Przychód netto − koszty brutto = dochód. */
export default function IncomeEquation({ data }: { data: MonthSummary }) {
  const t = useT();
  return (
    <>
      <section className="equation">
        <Term
          label={<span>{t("summary.revenueNet")}</span>}
          amount={data.revenue}
          note={t("summary.invoiceCount", { count: data.invoices.length })}
        />
        <Operator>−</Operator>
        <Term
          label={<span>{t("summary.costsGross")}</span>}
          amount={data.costsTotal}
          note={t("summary.categoryCount", { count: data.costs.length })}
        />
        <Operator>=</Operator>
        <Term
          result
          label={<Heading as="h2">{t("summary.income")}</Heading>}
          amount={data.income}
          note={t("summary.incomeNote")}
        />
      </section>
      {data.sellerPaysVat && data.costs.length > 0 && (
        <Text as="p" size="medium" color="muted">
          {t("summary.vatPayerNote")}
        </Text>
      )}
    </>
  );
}

type TermProps = { label: ReactNode; amount: string; note: string; result?: boolean };

function Term({ label, amount, note, result }: TermProps) {
  const lang = useLang();
  return (
    <div className={cx("term", result && "result")}>
      {label}
      <strong>{formatAmount(amount, "PLN", lang)}</strong>
      <Text size="small" color="muted">
        {note}
      </Text>
    </div>
  );
}

function Operator({ children }: { children: string }) {
  return (
    <span className="operator" aria-hidden="true">
      {children}
    </span>
  );
}
