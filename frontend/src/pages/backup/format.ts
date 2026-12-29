import type { Lang } from "../../i18n";
import { formatDate } from "../../lib/dates";

/** "2026-12-29T04:00:05+01:00" → "29.12.2026 04:00" (czas polski, taki podaje serwer) */
export const formatDateTime = (iso: string) => `${formatDate(iso.slice(0, 10))} ${iso.slice(11, 16)}`;

export function formatFileSize(bytes: number, lang: Lang): string {
  const [value, unit] = bytes < 1 << 20 ? [bytes / 1024, "kB"] : [bytes / (1 << 20), "MB"];
  const digits = { maximumFractionDigits: unit === "kB" ? 0 : 1 };
  return `${new Intl.NumberFormat(lang === "en" ? "en-GB" : "pl-PL", digits).format(value)} ${unit}`;
}
