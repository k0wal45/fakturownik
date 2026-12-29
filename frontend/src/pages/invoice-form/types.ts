import type { Dictionaries, Invoice, Preview } from "../../types";

/**
 * To, co formularz przekazuje swoim sekcjom. Rejestrację pól i błędy biorą same z useFormContext<Invoice>().
 * values: aktualna treść formularza, preview: kwoty, kurs i ostrzeżenia policzone przez serwer.
 */
export type SectionProps = { dict: Dictionaries; values: Invoice; preview: Preview | undefined };
