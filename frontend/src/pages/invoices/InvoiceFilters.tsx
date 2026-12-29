import { StageMarks, STATUSES } from "../../components/Stage";
import { useT } from "../../i18n";
import type { InvoiceSummary } from "../../types";
import { Field, Fields, Flex, Input, Select, ToggleGroup } from "../../ui";
import { SearchIcon } from "../../ui/icons";
import { monthsOf, withStatus, type Filters } from "./filters";
import styles from "./InvoiceFilters.module.css";

type Props = {
  invoices: InvoiceSummary[];
  /** Faktury po wyszukiwaniu i wyborze miesiąca: z nich pochodzą liczby na kafelkach. */
  found: InvoiceSummary[];
  filters: Filters;
  onChange: (filters: Filters) => void;
};

export default function InvoiceFilters({ invoices, found, filters, onChange }: Props) {
  const t = useT();
  const set = (patch: Partial<Filters>) => onChange({ ...filters, ...patch });
  return (
    <Fields className={styles.filters}>
      <ToggleGroup.Root
        className={styles.tiles}
        aria-label={t("invoices.status")}
        value={filters.status}
        onValueChange={(status) => set({ status })}
      >
        {(["", ...STATUSES] as const).map((s) => (
          <ToggleGroup.Item key={s} value={s} className={styles.tile}>
            <span className={styles.count}>{withStatus(found, s).length}</span>{" "}
            <span className={styles.name}>
              {s && <StageMarks status={s} />}
              <span>{t(s ? `status.${s}` : "invoices.all")}</span>
            </span>
          </ToggleGroup.Item>
        ))}
      </ToggleGroup.Root>
      <Field label={t("invoices.search")} span={3} className={styles.field}>
        <Flex align="center" gap={8}>
          <Input type="search" value={filters.query} onChange={(e) => set({ query: e.target.value })} />
          <SearchIcon />
        </Flex>
      </Field>
      <Field label={t("invoices.month")} span={2} className={styles.field}>
        <Select value={filters.month} onChange={(e) => set({ month: e.target.value })}>
          <option value="">{t("invoices.all")}</option>
          {monthsOf(invoices).map((m) => (
            <option key={m} value={m}>
              {m.split("-").reverse().join(".")}
            </option>
          ))}
        </Select>
      </Field>
    </Fields>
  );
}
