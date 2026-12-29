import { api } from "../../api";
import PageHeader from "../../components/PageHeader";
import { useT } from "../../i18n";
import { useLoad } from "../../lib/useLoad";
import { Button, Callout, Flex, SplitSection } from "../../ui";
import RestoreBackup from "./RestoreBackup";
import StoredBackups from "./StoredBackups";

type Props = { ksefEnv: string; onError: (e: unknown) => void };

export default function BackupPage({ ksefEnv, onError }: Props) {
  const t = useT();
  const { data, reload } = useLoad(api.backups, onError);
  return (
    <>
      <PageHeader title={t("backup.title")} />
      <Flex direction="column" gap={32} className="sections">
        <SplitSection title={t("backup.downloadTitle")} text={t("backup.contents")}>
          <Button asChild variant="solid">
            <a href="/api/backup/download" download>
              {t("backup.download")}
            </a>
          </Button>
          <Callout color="warning">{t("backup.private")}</Callout>
        </SplitSection>
        {data && (
          <>
            <StoredBackups backups={data} />
            <RestoreBackup maxUpload={data.maxUpload} ksefEnv={ksefEnv} onError={onError} onRestored={reload} />
          </>
        )}
      </Flex>
    </>
  );
}
