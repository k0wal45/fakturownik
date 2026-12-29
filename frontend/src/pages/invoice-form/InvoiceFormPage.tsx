import { useCallback } from "react";
import { api } from "../../api";
import Loading from "../../components/Loading";
import { todayISO } from "../../lib/dates";
import { useLoad } from "../../lib/useLoad";
import type { Dictionaries, InvoiceView } from "../../types";
import InvoiceForm from "./InvoiceForm";

type Props = {
  dict: Dictionaries;
  id: number;
  onIssued: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Pobiera dane do formularza nowej faktury (id = 0) albo edycji istniejącej. */
export default function InvoiceFormPage({ id, onError, ...props }: Props) {
  const load = useCallback(async () => {
    const [seller, contractors, existing, next] = await Promise.all([
      api.seller(),
      api.contractors(),
      id ? api.invoice(id) : null,
      id ? null : api.nextNumber(todayISO()),
    ]);
    return { seller, contractors, existing, number: next?.number ?? "" };
  }, [id]);
  const { data } = useLoad(load, onError);
  if (!data) return <Loading />;
  return <InvoiceForm {...data} {...props} id={id} onError={onError} />;
}
