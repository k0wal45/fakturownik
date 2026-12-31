import { useEffect, useState } from "react";
import { api } from "../api";
import type { Invoice, Preview } from "../types";
import { buyerId, toPayload } from "./invoice";

const DELAY_MS = 400;

/** Kwoty i ostrzeżenia z backendu, liczone chwilę po ostatniej zmianie formularza. */
export function usePreview(values: Invoice, id: number, lang: string, onError: (e: unknown) => void) {
  const [last, setLast] = useState<{ preview: Preview; party: string }>();
  const body = JSON.stringify(toPayload(values));
  useEffect(() => {
    let current = true;
    const timer = setTimeout(() => {
      const sent = JSON.parse(body) as Invoice;
      api.previewInvoice(sent, id).then(
        (preview) => {
          if (current) setLast({ preview, party: partyOf(sent) });
        },
        (e: unknown) => {
          if (current) onError(e);
        },
      );
    }, DELAY_MS);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  }, [body, id, lang, onError]);
  if (!last) return undefined;
  // zapamiętany wybór wersji PDF z kursem nie dotyczy już innego nabywcy ani innej waluty
  return last.party === partyOf(values) ? last.preview : { ...last.preview, plnConversion: undefined };
}

const partyOf = (inv: Invoice) => `${inv.currency} ${buyerId(inv.buyer)}`;
