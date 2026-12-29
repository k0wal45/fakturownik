import { useT } from "../../i18n";
import type { BackupPreview } from "../../types";
import { Button, Callout, Flex, Heading, Table, Text } from "../../ui";
import { formatDateTime } from "./format";
import styles from "./RestorePreview.module.css";

type Props = { preview: BackupPreview; ksefEnv: string; busy: boolean; onRestore: () => void };

/** Co jest w sprawdzonym pliku, obok tego, co jest teraz w aplikacji. */
export default function RestorePreview({ preview, ksefEnv, busy, onRestore }: Props) {
  const t = useT();
  return (
    <Flex direction="column" align="start" gap={16} className={styles.preview}>
      <Heading as="h3">{t("backup.preview", { date: formatDateTime(preview.createdAt) })}</Heading>
      <Text as="p" size="medium" color="muted">
        {t("backup.version", { version: preview.appVersion })}
      </Text>
      <Table.Root className={styles.table}>
        <Table.Header>
          <Table.Row>
            <Table.Cell />
            <Table.ColumnHeaderCell justify="end">{t("backup.inBackup")}</Table.ColumnHeaderCell>
            <Table.ColumnHeaderCell justify="end">{t("backup.now")}</Table.ColumnHeaderCell>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {(["invoices", "costs", "contractors"] as const).map((k) => (
            <Table.Row key={k}>
              <Table.RowHeaderCell>{t(`backup.${k}`)}</Table.RowHeaderCell>
              <Table.Cell justify="end">
                <strong>{preview.counts[k]}</strong>
              </Table.Cell>
              <Table.Cell justify="end">{preview.current[k]}</Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
      </Table.Root>
      {preview.otherKsefEnv && (
        <Callout color="warning">{t("backup.otherEnv", { backup: preview.ksefEnv, server: ksefEnv })}</Callout>
      )}
      <Callout color="warning">{t("backup.warning")}</Callout>
      <Button color="danger" disabled={busy} onClick={onRestore}>
        {t(busy ? "backup.replacing" : "backup.replace")}
      </Button>
    </Flex>
  );
}
