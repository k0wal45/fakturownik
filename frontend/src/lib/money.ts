const fmt = new Intl.NumberFormat("pl-PL", { style: "currency", currency: "PLN" });

export function formatGrosze(grosze: number): string {
  return fmt.format(grosze / 100);
}

/**
 * Zamienia tekst wpisany przez użytkownika ("123,45", "1 234.5", "12") na grosze.
 * Liczy na tekście, bez arytmetyki zmiennoprzecinkowej. Zwraca null dla błędnych danych.
 */
export function parseToGrosze(input: string): number | null {
  const s = input
    .replace(/[\s\u00a0]/g, "")
    .replace(/zł$/i, "")
    .replace(",", ".");
  const m = /^(\d{1,7})(?:\.(\d{1,2}))?$/.exec(s);
  if (!m) return null;
  const zl = parseInt(m[1], 10);
  const gr = parseInt((m[2] ?? "").padEnd(2, "0"), 10);
  return zl * 100 + gr;
}

/** Kwota z backendu ("1920.00") do wyświetlenia. Do obliczeń nie używać. */
export function formatAmount(amount: string, currency: string, lang: "pl" | "en"): string {
  return new Intl.NumberFormat(lang === "en" ? "en-GB" : "pl-PL", {
    style: "currency",
    currency,
    currencyDisplay: "code",
  }).format(Number(amount));
}
