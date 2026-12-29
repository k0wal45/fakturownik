import { useState, type FormEvent } from "react";
import { api, ApiError, type FieldErrors } from "../api";
import { useT } from "../i18n";
import { cleanKsefNumber, isKsefNumber } from "../lib/checks";
import { openModal } from "../lib/dialog";
import type { Dictionaries, InvoiceView } from "../types";
import Field from "./Field";
import FileField from "./FileField";
import { useConfirm } from "./useConfirm";

type Props = {
  invoice: InvoiceView;
  ksef: Dictionaries["ksef"];
  onChange: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Instrukcja wysyłki do KSeF, a po wpisaniu numeru: numer i link weryfikacyjny. */
export default function KsefPanel({ invoice, ksef, onChange, onError }: Props) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const { ask, dialog } = useConfirm();
  const hasNumber = invoice.ksefNumber !== "";

  async function remove() {
    const confirmed = await ask({
      title: t("ksef.removeTitle"),
      text: t("ksef.removeText"),
      action: t("ksef.remove"),
    });
    if (!confirmed) return;
    try {
      onChange(await api.removeKsef(invoice.id));
    } catch (e) {
      onError(e);
    }
  }

  return (
    <section className="card form">
      <h2>{t(hasNumber ? "ksef.number" : "ksef.title")}</h2>
      {ksef.env !== "prod" && <p className="note">{t(`ksef.env.${ksef.env}`)}</p>}
      {hasNumber ? (
        <>
          <p>
            <code>{invoice.ksefNumber}</code>
          </p>
          <p>
            <a href={invoice.qrUrl} target="_blank" rel="noreferrer">
              {t("ksef.verify")}
            </a>
          </p>
          {invoice.hasUpo && (
            <p>
              <a href={`/api/invoices/${invoice.id}/upo`} download>
                {t("ksef.downloadUpo")}
              </a>
            </p>
          )}
        </>
      ) : (
        <ol className="steps">
          <li>{t("ksef.step1")}</li>
          <li>
            {t("ksef.step2")}{" "}
            <a href={ksef.appUrl} target="_blank" rel="noreferrer">
              {new URL(ksef.appUrl).host}
            </a>
          </li>
          <li>{t("ksef.step3")}</li>
          <li>{t("ksef.step4")}</li>
          <li>{t("ksef.step5")}</li>
        </ol>
      )}
      <div className="actions">
        <button className={hasNumber ? undefined : "primary"} onClick={() => setOpen(true)}>
          {t(hasNumber ? "ksef.change" : "ksef.enter")}
        </button>
        {hasNumber && (
          <button className="danger" onClick={remove}>
            {t("ksef.remove")}
          </button>
        )}
      </div>
      {dialog}
      {open && (
        <KsefDialog
          invoice={invoice}
          onClose={() => setOpen(false)}
          onSaved={(v) => {
            setOpen(false);
            onChange(v);
          }}
        />
      )}
    </section>
  );
}

const XML = ".xml,application/xml,text/xml";

type DialogProps = { invoice: InvoiceView; onClose: () => void; onSaved: (v: InvoiceView) => void };

function KsefDialog({ invoice, onClose, onSaved }: DialogProps) {
  const t = useT();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<string[]>([]);
  const [errors, setErrors] = useState<FieldErrors>({});

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const input = (name: string) => e.currentTarget.elements.namedItem(name) as HTMLInputElement;
    const number = cleanKsefNumber(input("ksefNumber").value);
    const form = new FormData();
    form.set("ksefNumber", number);
    for (const name of ["upo", "xml"]) {
      const file = input(name).files?.[0];
      if (file) form.set(name, file);
    }
    const hasUpo = invoice.hasUpo || form.has("upo");
    setMessage([]);
    if (number === "" ? !hasUpo : !isKsefNumber(number)) {
      setErrors({ ksefNumber: t(number === "" ? "v.ksefMissing" : "v.ksefNumber") });
      return;
    }
    setErrors({});
    setBusy(true);
    try {
      onSaved(await api.addKsef(invoice.id, form));
    } catch (err) {
      setBusy(false);
      if (err instanceof ApiError) setErrors(err.fields);
      setMessage(
        err instanceof ApiError
          ? [err.message, ...err.details]
          : [err instanceof Error ? err.message : t("error.unknown")],
      );
    }
  }

  return (
    <dialog className="wide" ref={openModal} aria-labelledby="ksef-dialog-title" onClose={onClose}>
      <form className="dialog" onSubmit={submit} noValidate>
        <h2 id="ksef-dialog-title">{t(invoice.ksefNumber ? "ksef.change" : "ksef.enter")}</h2>
        <div className="fields">
          <Field label={t("ksef.number")} error={errors.ksefNumber} hint={t("ksef.numberHint")}>
            {(c) => (
              <input {...c} name="ksefNumber" defaultValue={invoice.ksefNumber} autoComplete="off" spellCheck={false} />
            )}
          </Field>
          <FileField
            label={t("ksef.upo")}
            error={errors.upo}
            hint={t("ksef.upoHint")}
            optional
            name="upo"
            accept={XML}
          />
          <FileField
            label={t("ksef.xml")}
            error={errors.xml}
            hint={t("ksef.xmlHint")}
            optional
            name="xml"
            accept={XML}
          />
        </div>
        {message.length > 0 && (
          <div className="alert" role="alert">
            {message.map((m) => (
              <p key={m}>{m}</p>
            ))}
          </div>
        )}
        <div className="dialog-actions">
          {/* close() oddaje fokus przyciskowi, który otworzył okno */}
          <button type="button" disabled={busy} onClick={(e) => e.currentTarget.closest("dialog")?.close()}>
            {t("common.cancel")}
          </button>
          <button className="primary" disabled={busy}>
            {t(busy ? "common.saving" : "common.save")}
          </button>
        </div>
      </form>
    </dialog>
  );
}
