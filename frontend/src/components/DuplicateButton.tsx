import { useState } from "react";
import { api } from "../api";
import { useT } from "../i18n";
import { navigate } from "../lib/route";
import { Button } from "../ui";

type Props = { id: number; variant?: "outline" | "quiet"; size?: "small"; onError: (e: unknown) => void };

/** Tworzy wersję roboczą z tymi samymi danymi, nowym numerem i datami, i otwiera ją do edycji. */
export default function DuplicateButton({ id, onError, ...look }: Props) {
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
    <Button {...look} disabled={busy} onClick={duplicate}>
      {t("invoices.duplicate")}
    </Button>
  );
}
