// "always": po polsku liczby czterocyfrowe są domyślnie bez odstępu, a w kolumnie obok "17 746,19" to razi
const fmt = new Intl.NumberFormat("pl-PL", { style: "currency", currency: "PLN", useGrouping: "always" });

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

// Zapis liczb jest wspólny dla obu języków interfejsu i dla PDF: "1 920,00".

/** Kwota z backendu ("1920.00") do wyświetlenia. Do obliczeń nie używać. */
export function formatAmount(amount: string, currency: string): string {
  return new Intl.NumberFormat("pl-PL", {
    style: "currency",
    currency,
    currencyDisplay: "code",
    useGrouping: "always",
  }).format(Number(amount));
}

/** Kurs z backendu ("4.2815"): bez zaokrąglania i dopisywania zer. */
export function formatRate(rate: string): string {
  return rate.replace(".", ",");
}

const whole = new Intl.NumberFormat("pl-PL", { useGrouping: "always", maximumFractionDigits: 0 });

/** Kwota w pełnych złotych ("8220"). */
export function formatWhole(amount: string): string {
  return whole.format(Number(amount));
}

/** Ta sama kwota bez waluty, do kolumn tabeli. */
export function formatNumber(amount: string): string {
  return new Intl.NumberFormat("pl-PL", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
    useGrouping: "always",
  }).format(Number(amount));
}
