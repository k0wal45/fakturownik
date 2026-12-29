import { useLang, useT } from "../../i18n";
import { formatDate } from "../../lib/dates";
import { buyerId } from "../../lib/invoice";
import { formatAmount } from "../../lib/money";
import type { InvoiceView } from "../../types";
import { DataList, Text } from "../../ui";
import styles from "./InvoiceFacts.module.css";

/** Pasek najważniejszych danych. Z pliku pobranego z KSeF znamy tylko nabywcę, datę i kwotę. */
export default function InvoiceFacts({ invoice: v }: { invoice: InvoiceView }) {
  const t = useT();
  const lang = useLang();
  const inv = v.invoice;
  const period = !v.hasKsefXml && inv.saleDateMode === "PERIOD" && inv.periodFrom && inv.periodTo;
  return (
    <DataList.Root>
      <DataList.Item span={period ? 4 : 6}>
        <DataList.Label>{t("invoices.buyer")}</DataList.Label>
        <DataList.Value>{v.buyerName || "—"}</DataList.Value>
        {!v.hasKsefXml && (
          <Text asChild size="small" color="muted">
            <dd>{buyerId(inv.buyer)}</dd>
          </Text>
        )}
      </DataList.Item>
      <DataList.Item span={period ? 2 : 3} half>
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
      <DataList.Item span={3} half={!period}>
        <DataList.Label>{t("invoices.gross")}</DataList.Label>
        <DataList.Value className={styles.sum}>
          {v.gross ? formatAmount(v.gross, v.currency, lang) : "—"}
        </DataList.Value>
      </DataList.Item>
    </DataList.Root>
  );
}
