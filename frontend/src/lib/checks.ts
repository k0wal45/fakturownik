// Sumy kontrolne. Backend sprawdza je ponownie: tutaj służą szybkiej podpowiedzi.

/** Usuwa separatory i zmienia litery na wielkie, tak jak backend. */
export function cleanId(value: string): string {
  return value.replace(/[\s\-./]/g, "").toUpperCase();
}

export function validNip(value: string): boolean {
  const nip = cleanId(value).replace(/^PL/, "");
  if (!/^[1-9]((\d[1-9])|([1-9]\d))\d{7}$/.test(nip)) return false;
  const weights = [6, 5, 7, 2, 3, 4, 5, 6, 7];
  const sum = weights.reduce((acc, w, i) => acc + w * Number(nip[i]), 0);
  return sum % 11 === Number(nip[9]);
}

export function validIban(value: string): boolean {
  let iban = cleanId(value);
  if (/^\d{26}$/.test(iban)) iban = "PL" + iban;
  if (!/^[A-Z]{2}\d{2}[A-Z0-9]{11,30}$/.test(iban) || (iban.startsWith("PL") && iban.length !== 28)) return false;
  let rem = 0;
  for (const c of iban.slice(4) + iban.slice(0, 4)) {
    const v = parseInt(c, 36);
    rem = (rem * (v > 9 ? 100 : 10) + v) % 97;
  }
  return rem === 1;
}

/** Porządkuje numer wklejony z Aplikacji Podatnika. */
export function cleanKsefNumber(value: string): string {
  return value.replace(/\s/g, "").toUpperCase();
}

/** Format i suma CRC-8 numeru KSeF (wielomian 0x07). */
export function isKsefNumber(value: string): boolean {
  if (!/^\d{10}-20\d{6}-[0-9A-F]{12}-[0-9A-F]{2}$/.test(value)) return false;
  let crc = 0;
  for (const c of value.slice(0, 32)) {
    crc ^= c.charCodeAt(0);
    for (let i = 0; i < 8; i++) crc = crc & 0x80 ? ((crc << 1) ^ 0x07) & 0xff : crc << 1;
  }
  return crc === parseInt(value.slice(33), 16);
}

/** Zapis liczby dla backendu: "1 234,50" → "1234.50". */
export function cleanNumber(value: string): string {
  return value.replace(/[\s\u00a0]/g, "").replace(",", ".");
}
