import { useState, type FormEvent } from "react";
import { api, ApiError } from "../api";
import FileField from "../components/FileField";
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
    <div className="stack narrow">
      <h1>{t("backup.title")}</h1>
      <section className="card form">
        <p>{t("backup.contents")}</p>
        <p className="note">{t("backup.private")}</p>
        <a className="button primary" href="/api/backup/download" download>
          {t("backup.download")}
        </a>
      </section>

      {data && (
        <section className="card form">
          <h2>{t("backup.stored")}</h2>
          <p className="muted">{data.keep > 0 ? t("backup.keep", { count: data.keep }) : t("backup.keepOff")}</p>
          <p className="muted">{t("backup.sameDisk")}</p>
          {data.items.length === 0 && <p>{t("backup.none")}</p>}
          <ul className="costs">
            {data.items.map((b) => (
              <li key={b.name}>
                <div className="cost-main">
                  <span>{dateTime(b.createdAt)}</span>
                  <span className="cost-meta">
                    {t(`backup.${b.kind}`)}, {fileSize(b.size, lang)}
                  </span>
                </div>
                <a
                  className="button"
                  href={`/api/backup/files/${b.name}`}
                  aria-label={t("backup.getOne", { date: dateTime(b.createdAt) })}
                  download
                >
                  {t("backup.get")}
                </a>
              </li>
            ))}
          </ul>
        </section>
      )}

      {data && <Restore maxUpload={data.maxUpload} ksefEnv={ksefEnv} onError={onError} onRestored={reload} />}
    </div>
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
    <section className="card form">
      <h2>{t("backup.restore")}</h2>
      <p className="muted">{t("backup.restoreHint")}</p>
      <form className="form" onSubmit={check}>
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
        <div className="actions">
          <button disabled={!file || busy}>{t(busy && !preview ? "backup.checking" : "backup.check")}</button>
        </div>
      </form>
      {saved && (
        <p className="ok" role="status">
          {t("backup.done", { name: saved })}
        </p>
      )}
      {preview && (
        <>
          <h2>{t("backup.preview", { date: dateTime(preview.createdAt) })}</h2>
          <table className="totals">
            <thead>
              <tr>
                <td />
                <th scope="col">{t("backup.inBackup")}</th>
                <th scope="col">{t("backup.now")}</th>
              </tr>
            </thead>
            <tbody>
              {(["invoices", "costs", "contractors"] as const).map((k) => (
                <tr key={k}>
                  <th scope="row">{t(`backup.${k}`)}</th>
                  <td>{preview.counts[k]}</td>
                  <td>{preview.current[k]}</td>
                </tr>
              ))}
            </tbody>
          </table>
          <p className="muted">{t("backup.version", { version: preview.appVersion })}</p>
          {preview.otherKsefEnv && (
            <p className="note">{t("backup.otherEnv", { backup: preview.ksefEnv, server: ksefEnv })}</p>
          )}
          <p className="alert">{t("backup.warning")}</p>
          <div className="actions">
            <button className="primary" disabled={busy} onClick={() => void restore(preview)}>
              {t(busy ? "backup.replacing" : "backup.replace")}
            </button>
          </div>
        </>
      )}
      {dialog}
    </section>
  );
}
