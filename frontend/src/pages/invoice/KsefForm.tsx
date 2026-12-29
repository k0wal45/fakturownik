import { useState, type FormEvent } from "react";
import { api, ApiError, type FieldErrors } from "../../api";
import ErrorMessage from "../../components/ErrorMessage";
import { useT } from "../../i18n";
import { cleanKsefNumber, isKsefNumber } from "../../lib/checks";
import type { InvoiceView } from "../../types";
import { Button, Dialog, Field, Fields, FileField, Input } from "../../ui";

const XML = ".xml,application/xml,text/xml";

type Props = { invoice: InvoiceView; onSaved: (v: InvoiceView) => void };

/** Treść okna, w którym wpisuje się numer KSeF i dołącza UPO oraz plik pobrany z KSeF. */
export default function KsefForm({ invoice, onSaved }: Props) {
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
    <Dialog.Body asChild>
      <form onSubmit={submit} noValidate>
        <Dialog.Title>{t(invoice.ksefNumber ? "ksef.change" : "ksef.enter")}</Dialog.Title>
        <Fields>
          <Field label={t("ksef.number")} error={errors.ksefNumber} hint={t("ksef.numberHint")}>
            <Input name="ksefNumber" defaultValue={invoice.ksefNumber} autoComplete="off" spellCheck={false} />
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
        </Fields>
        <ErrorMessage messages={message} />
        <Dialog.Actions>
          <Dialog.Close disabled={busy}>{t("common.cancel")}</Dialog.Close>
          <Button type="submit" variant="solid" disabled={busy}>
            {t(busy ? "common.saving" : "common.save")}
          </Button>
        </Dialog.Actions>
      </form>
    </Dialog.Body>
  );
}
