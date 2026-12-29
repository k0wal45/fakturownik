import type { z } from "zod";

/** Pierwszy błąd każdego pola, np. { nip: "…" }. */
export function firstErrors(error: z.ZodError): Record<string, string> {
  const out: Record<string, string> = {};
  for (const issue of error.issues) out[issue.path.join(".")] ??= issue.message;
  return out;
}

/** Przenosi użytkownika do pierwszego błędnego pola, gdy tylko pojawi się na stronie. */
export function focusFirstError() {
  requestAnimationFrame(() => document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus());
}
