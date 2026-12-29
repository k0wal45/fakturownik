import { useEffect, useState } from "react";
import { api } from "../api";
import type { Invoice, Preview } from "../types";
import { toPayload } from "./invoice";

const DELAY_MS = 400;

/** Kwoty i ostrzeżenia z backendu, liczone chwilę po ostatniej zmianie formularza. */
export function usePreview(values: Invoice, id: number, lang: string, onError: (e: unknown) => void) {
  const [preview, setPreview] = useState<Preview>();
  const body = JSON.stringify(toPayload(values));
  useEffect(() => {
    let current = true;
    const timer = setTimeout(() => {
      api.previewInvoice(JSON.parse(body) as Invoice, id).then(
        (p) => {
          if (current) setPreview(p);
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
  return preview;
}
