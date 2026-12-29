import type { SelectHTMLAttributes } from "react";
import { useLang, useT } from "../i18n";
import type { Country } from "../types";

type Props = SelectHTMLAttributes<HTMLSelectElement> & { countries: Country[]; showCode?: boolean };

export default function CountrySelect({ countries, showCode, ...props }: Props) {
  const t = useT();
  const lang = useLang();
  const sorted = countries.toSorted((a, b) => a.label[lang].localeCompare(b.label[lang], lang));
  return (
    <select {...props}>
      <option value="">{t("common.choose")}</option>
      {sorted.map((c) => (
        <option key={c.code} value={c.code}>
          {showCode ? `${c.code} – ${c.label[lang]}` : c.label[lang]}
        </option>
      ))}
    </select>
  );
}
