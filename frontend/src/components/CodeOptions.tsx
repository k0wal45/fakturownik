import { useLang, type Lang } from "../i18n";

/** Pozycje listy wyboru ze słownika z serwera, z nazwami w języku interfejsu. */
export default function CodeOptions({ items }: { items: { code: string; label: Record<Lang, string> }[] }) {
  const lang = useLang();
  return items.map((o) => (
    <option key={o.code} value={o.code}>
      {o.label[lang]}
    </option>
  ));
}
