import { useT } from "../../i18n";
import { formatDate } from "../../lib/dates";
import { buyerId } from "../../lib/invoice";
import { formatAmount, formatRate } from "../../lib/money";
import type { InvoiceView } from "../../types";
import { DataList, Text } from "../../ui";
import styles from "./InvoiceFacts.module.css";

/** Pasek najważniejszych danych. Z pliku pobranego z KSeF znamy tylko nabywcę, datę i kwotę. */
export default function InvoiceFacts({ invoice: v }: { invoice: InvoiceView }) {
  const t = useT();
  const inv = v.invoice;
  const period = !v.hasKsefXml && inv.saleDateMode === "PERIOD" && inv.periodFrom && inv.periodTo;
  const foreign = v.currency !== "PLN" && v.currency !== "";
  const twoRows = foreign && period;
  return (
    <DataList.Root>
      <DataList.Item span={foreign === Boolean(period) ? 6 : 4}>
        <DataList.Label>{t("invoices.buyer")}</DataList.Label>
        <DataList.Value>{v.buyerName || "—"}</DataList.Value>
        {!v.hasKsefXml && (
          <Text asChild size="small" color="muted">
            <dd>{buyerId(inv.buyer)}</dd>
          </Text>
        )}
      </DataList.Item>
      <DataList.Item span={twoRows || (!period && !foreign) ? 3 : 2} half={!period && !foreign}>
        <DataList.Label>{t("invoices.date")}</DataList.Label>
        <DataList.Value>{v.issueDate ? formatDate(v.issueDate) : "—"}</DataList.Value>
      </DataList.Item>
      {period && (
        <DataList.Item span={3}>
          <DataList.Label>{t("detail.period")}</DataList.Label>
          <DataList.Value>
            {formatDate(inv.periodFrom)} – {formatDate(inv.periodTo)}
          </DataList.Value>
        </DataList.Item>
      )}
      {foreign && <RateItem invoice={v} span={twoRows ? 6 : 3} />}
      <DataList.Item span={twoRows ? 6 : 3} half={!period && !foreign}>
        <DataList.Label>{t("invoices.gross")}</DataList.Label>
        <DataList.Value className={styles.sum}>{v.gross ? formatAmount(v.gross, v.currency) : "—"}</DataList.Value>
        {v.grossPln && (
          <Text asChild size="small" color="muted">
            <dd>{formatAmount(v.grossPln, "PLN")}</dd>
          </Text>
        )}
      </DataList.Item>
    </DataList.Root>
  );
}

/** Kurs widać zawsze, także gdy PDF ma być bez przeliczenia na złote. */
function RateItem({ invoice: v, span }: { invoice: InvoiceView; span: 3 | 6 }) {
  const t = useT();
  const r = v.rate;
  return (
    <DataList.Item span={span}>
      <DataList.Label>{t("form.rate")}</DataList.Label>
      <DataList.Value>{r ? `1 ${v.currency} = ${formatRate(r.rate)} PLN` : "—"}</DataList.Value>
      <Text asChild size="small" color="muted">
        <dd>{rateNote()}</dd>
      </Text>
    </DataList.Item>
  );

  function rateNote() {
    if (!r) {
      if (v.status === "DRAFT") return t("detail.rateNoneDraft");
      return t(v.hasKsefXml ? "detail.rateNoneKsef" : "detail.rateNone");
    }
    if (!r.table) return t(v.hasKsefXml ? "detail.rateFromKsef" : "form.rateManual");
    const table = t("detail.rateTable", { table: r.table, date: formatDate(r.date ?? "") });
    return r.provisional ? `${table} (${t("detail.rateProvisional")})` : table;
  }
}
