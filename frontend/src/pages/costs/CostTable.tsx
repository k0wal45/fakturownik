import type { CostList } from "../../api";
import { useT } from "../../i18n";
import { formatDate } from "../../lib/dates";
import { formatGrosze } from "../../lib/money";
import { Button, Table, VisuallyHidden } from "../../ui";

type Props = { costs: CostList["items"]; onRemove: (id: number, name: string) => void };

export default function CostTable({ costs, onRemove }: Props) {
  const t = useT();
  return (
    <Table.Root cards className="costs">
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeaderCell>{t("costs.date")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("costs.description")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("costs.category")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell justify="end">{t("costs.gross")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>
            <VisuallyHidden>{t("common.actions")}</VisuallyHidden>
          </Table.ColumnHeaderCell>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {costs.map((c) => (
          <Table.Row key={c.id}>
            <Table.Cell className="date">{formatDate(c.date)}</Table.Cell>
            <Table.RowHeaderCell>{c.description}</Table.RowHeaderCell>
            <Table.Cell className="category">{c.category}</Table.Cell>
            <Table.Cell justify="end">
              <strong>{formatGrosze(c.amount)}</strong>
            </Table.Cell>
            <Table.Cell className="row-actions">
              <Button
                variant="quiet"
                size="small"
                color="danger"
                aria-label={t("costs.deleteItem", { name: c.description })}
                onClick={() => onRemove(c.id, c.description)}
              >
                {t("costs.delete")}
              </Button>
            </Table.Cell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  );
}
