import { useLang, useT } from "../../i18n";
import type { BackupList } from "../../types";
import { Button, SplitSection, Table, Text, VisuallyHidden } from "../../ui";
import { formatDateTime, formatFileSize } from "./format";

/** Kopie, które serwer robi sam: codzienne i sprzed przywracania. */
export default function StoredBackups({ backups }: { backups: BackupList }) {
  const t = useT();
  return (
    <SplitSection title={t("backup.stored")} text={t("backup.sameDisk")}>
      {backups.items.length === 0 ? <p>{t("backup.none")}</p> : <BackupTable items={backups.items} />}
      <Text as="p" size="medium" color="muted">
        {backups.keep > 0 ? t("backup.keep", { count: backups.keep }) : t("backup.keepOff")}
      </Text>
    </SplitSection>
  );
}

function BackupTable({ items }: Pick<BackupList, "items">) {
  const t = useT();
  const lang = useLang();
  return (
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeaderCell>{t("backup.date")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("backup.kindAndSize")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>
            <VisuallyHidden>{t("common.actions")}</VisuallyHidden>
          </Table.ColumnHeaderCell>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {items.map((b) => (
          <Table.Row key={b.name}>
            <Table.RowHeaderCell>{formatDateTime(b.createdAt)}</Table.RowHeaderCell>
            <Table.Cell>
              {t(`backup.${b.kind}`)}, {formatFileSize(b.size, lang)}
            </Table.Cell>
            <Table.Cell className="row-actions">
              <Button asChild variant="ghost" size="small">
                <a
                  href={`/api/backup/files/${b.name}`}
                  aria-label={t("backup.getOne", { date: formatDateTime(b.createdAt) })}
                  download
                >
                  {t("backup.get")}
                </a>
              </Button>
            </Table.Cell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  );
}
