import { useState, type FormEvent } from "react";
import { api, ApiError } from "../api";
import FileField from "../components/FileField";
import Split from "../components/Split";
import { useConfirm } from "../components/useConfirm";
import { useLang, useT, type Lang } from "../i18n";
import { formatDate } from "../lib/dates";
import { useLoad } from "../lib/useLoad";
import type { BackupPreview } from "../types";

type Props = { ksefEnv: string; onError: (e: unknown) => void };

/** "2026-12-29T04:00:05+01:00" → "29.12.2026 04:00" (czas polski, taki podaje serwer) */
const dateTime = (iso: string) => `${formatDate(iso.slice(0, 10))} ${iso.slice(11, 16)}`;

function fileSize(bytes: number, lang: Lang): string {
  const [value, unit] = bytes < 1 << 20 ? [bytes / 1024, "kB"] : [bytes / (1 << 20), "MB"];
  const digits = { maximumFractionDigits: unit === "kB" ? 0 : 1 };
  return `${new Intl.NumberFormat(lang === "en" ? "en-GB" : "pl-PL", digits).format(value)} ${unit}`;
}

export default function Backup({ ksefEnv, onError }: Props) {
  const t = useT();
  const lang = useLang();
  const { data, reload } = useLoad(api.backups, onError);

  return (
    <>
      <div className="title-row">
        <h1>{t("backup.title")}</h1>
      </div>
      <div className="sections">
        <Split title={t("backup.downloadTitle")} text={t("backup.contents")}>
          <a className="button primary" href="/api/backup/download" download>
            {t("backup.download")}
          </a>
          <p className="note">{t("backup.private")}</p>
        </Split>
        {data && (
          <Split title={t("backup.stored")} text={t("backup.sameDisk")}>
            {data.items.length === 0 ? (
              <p>{t("backup.none")}</p>
            ) : (
              <table>
                <thead>
                  <tr>
                    <th scope="col">{t("backup.date")}</th>
                    <th scope="col">{t("backup.kindAndSize")}</th>
                    <th scope="col">
                      <span className="visually-hidden">{t("common.actions")}</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {data.items.map((b) => (
                    <tr key={b.name}>
                      <th scope="row">{dateTime(b.createdAt)}</th>
                      <td>
                        {t(`backup.${b.kind}`)}, {fileSize(b.size, lang)}
                      </td>
                      <td className="row-actions">
                        <a
                          className="button small"
                          href={`/api/backup/files/${b.name}`}
                          aria-label={t("backup.getOne", { date: dateTime(b.createdAt) })}
                          download
                        >
                          {t("backup.get")}
                        </a>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
            <p className="hint">{data.keep > 0 ? t("backup.keep", { count: data.keep }) : t("backup.keepOff")}</p>
          </Split>
        )}
        {data && <Restore maxUpload={data.maxUpload} ksefEnv={ksefEnv} onError={onError} onRestored={reload} />}
      </div>
    </>
  );
}

type RestoreProps = Props & { maxUpload: number; onRestored: () => void };

function Restore({ maxUpload, ksefEnv, onError, onRestored }: RestoreProps) {
  const t = useT();
  const lang = useLang();
  const [file, setFile] = useState<File>();
  const [preview, setPreview] = useState<BackupPreview>();
  const [error, setError] = useState("");
  const [saved, setSaved] = useState("");
  const [busy, setBusy] = useState(false);
  const { ask, dialog } = useConfirm();
  const limit = fileSize(maxUpload, lang);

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
      text: t("backup.confirmText", { date: dateTime(p.createdAt) }),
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
    <Split title={t("backup.restore")} text={t("backup.restoreHint")}>
      <form className="restore" onSubmit={check}>
        <div className="fields">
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
        </div>
        <button disabled={!file || busy}>{t(busy && !preview ? "backup.checking" : "backup.check")}</button>
      </form>
      {saved && (
        <p className="ok" role="status">
          {t("backup.done", { name: saved })}
        </p>
      )}
      {preview && (
        <div className="restore preview">
          <h3>{t("backup.preview", { date: dateTime(preview.createdAt) })}</h3>
          <p className="hint">{t("backup.version", { version: preview.appVersion })}</p>
          <table>
            <thead>
              <tr>
                <td />
                <th scope="col" className="amount">
                  {t("backup.inBackup")}
                </th>
                <th scope="col" className="amount">
                  {t("backup.now")}
                </th>
              </tr>
            </thead>
            <tbody>
              {(["invoices", "costs", "contractors"] as const).map((k) => (
                <tr key={k}>
                  <th scope="row">{t(`backup.${k}`)}</th>
                  <td className="amount">
                    <strong>{preview.counts[k]}</strong>
                  </td>
                  <td className="amount">{preview.current[k]}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {preview.otherKsefEnv && (
            <p className="note">{t("backup.otherEnv", { backup: preview.ksefEnv, server: ksefEnv })}</p>
          )}
          <p className="note">{t("backup.warning")}</p>
          <button type="button" className="danger" disabled={busy} onClick={() => void restore(preview)}>
            {t(busy ? "backup.replacing" : "backup.replace")}
          </button>
        </div>
      )}
      {dialog}
    </Split>
  );
}
