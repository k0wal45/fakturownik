import { useRef } from "react";
import { useFormContext } from "react-hook-form";
import { api } from "../../api";
import { addDays, daysBetween, MIN_DATE } from "../../lib/dates";
import type { Invoice } from "../../types";

/** Po zmianie daty wystawienia: ten sam odstęp do terminu płatności i numer z nowego miesiąca. */
export function useIssueDateChange(suggestedNumber: string, onError: (e: unknown) => void) {
  const { getValues, setValue, formState } = useFormContext<Invoice>();
  const suggested = useRef({ number: suggestedNumber, issueDate: formState.defaultValues?.issueDate ?? "" });

  return async function issueDateChanged(date: string) {
    // w trakcie wpisywania roku przeglądarka zgłasza daty typu 0002-12-29
    if (date < MIN_DATE) return;
    const before = suggested.current;
    suggested.current = { ...before, issueDate: date };
    const due = getValues("payment.dueDate");
    if (due) setValue("payment.dueDate", addDays(date, daysBetween(before.issueDate, due)));
    // numer zmieniony ręcznie zostaje
    if (getValues("number") !== before.number || date.slice(0, 7) === before.issueDate.slice(0, 7)) return;
    try {
      const next = await api.nextNumber(date);
      if (getValues("number") !== before.number || suggested.current.issueDate !== date) return;
      setValue("number", next.number);
      suggested.current = { number: next.number, issueDate: date };
    } catch (e) {
      onError(e);
    }
  };
}
