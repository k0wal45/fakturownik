import { useState } from "react";
import { api } from "../api";
import { useT } from "../i18n";
import { navigate } from "../lib/route";

type Props = { id: number; className?: string; onError: (e: unknown) => void };

/** Tworzy wersję roboczą z tymi samymi danymi, nowym numerem i datami, i otwiera ją do edycji. */
export default function DuplicateButton({ id, className, onError }: Props) {
  const t = useT();
  const [busy, setBusy] = useState(false);
  async function duplicate() {
    setBusy(true);
    try {
      const copy = await api.duplicateInvoice(id);
      navigate(`invoices/${copy.id}/edit`);
    } catch (e) {
      onError(e);
      setBusy(false);
    }
  }
  return (
    <button type="button" className={className} disabled={busy} onClick={duplicate}>
      {t("invoices.duplicate")}
    </button>
  );
}
