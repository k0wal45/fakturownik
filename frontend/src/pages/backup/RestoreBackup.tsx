import { useState, type FormEvent } from "react";
import { api, ApiError } from "../../api";
import { useConfirm } from "../../components/useConfirm";
import { useLang, useT } from "../../i18n";
import type { BackupPreview } from "../../types";
import { Button, Callout, Fields, FileField, Flex, SplitSection } from "../../ui";
import { formatDateTime, formatFileSize } from "./format";
import RestorePreview from "./RestorePreview";

type Props = { maxUpload: number; ksefEnv: string; onError: (e: unknown) => void; onRestored: () => void };

/** Przywracanie w dwóch krokach: sprawdzenie pliku, a potem zastąpienie danych. */
export default function RestoreBackup({ maxUpload, ksefEnv, onError, onRestored }: Props) {
  const t = useT();
  const lang = useLang();
  const [file, setFile] = useState<File>();
  const [preview, setPreview] = useState<BackupPreview>();
  const [error, setError] = useState("");
  const [saved, setSaved] = useState("");
  const [busy, setBusy] = useState(false);
  const { ask, dialog } = useConfirm();
  const limit = formatFileSize(maxUpload, lang);

  /** Błędy samego pliku pokazujemy przy polu, a pozostałe na górze strony. */
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError("");
    setSaved("");
    try {
      await action();
    } catch (e) {
      setPreview(undefined);
      if (e instanceof ApiError && [409, 413, 422].includes(e.status)) setError(e.message);
      else onError(e);
    } finally {
      setBusy(false);
    }
  }

  function check(e: FormEvent) {
    e.preventDefault();
    if (!file) return;
    if (file.size > maxUpload) {
      setError(t("backup.tooBig", { limit }));
      return;
    }
    void run(async () => setPreview(await api.inspectBackup(file)));
  }

  async function restore(p: BackupPreview) {
    const confirmed = await ask({
      title: t("backup.confirmTitle"),
      text: t("backup.confirmText", { date: formatDateTime(p.createdAt) }),
      action: t("backup.confirmAction"),
    });
    if (!confirmed) return;
    void run(async () => {
      const done = await api.restoreBackup(p.token);
      setPreview(undefined);
      setSaved(done.saved);
      onRestored();
    });
  }

  return (
    <SplitSection title={t("backup.restore")} text={t("backup.restoreHint")}>
      <Flex asChild direction="column" align="start" gap={16}>
        <form onSubmit={check}>
          <Fields>
            <FileField
              label={t("backup.file", { limit })}
              error={error}
              accept=".zip,application/zip"
              onChange={(e) => {
                setFile(e.target.files?.[0]);
                setPreview(undefined);
                setError("");
              }}
            />
          </Fields>
          <Button type="submit" disabled={!file || busy}>
            {t(busy && !preview ? "backup.checking" : "backup.check")}
          </Button>
        </form>
      </Flex>
      {saved && (
        <Callout color="accent" role="status">
          {t("backup.done", { name: saved })}
        </Callout>
      )}
      {preview && <RestorePreview preview={preview} ksefEnv={ksefEnv} busy={busy} onRestore={() => restore(preview)} />}
      {dialog}
    </SplitSection>
  );
}
