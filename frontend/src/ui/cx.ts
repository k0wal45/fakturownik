/** Skleja nazwy klas i pomija puste. */
export const cx = (...names: (string | false | undefined)[]) => names.filter(Boolean).join(" ");
