import type { ComponentProps } from "react";
import { useLang, useT } from "../i18n";
import type { Country } from "../types";
import { Select } from "../ui";

type Props = ComponentProps<typeof Select> & { countries: Country[]; showCode?: boolean };

export default function CountrySelect({ countries, showCode, ...props }: Props) {
  const t = useT();
  const lang = useLang();
  const sorted = countries.toSorted((a, b) => a.label[lang].localeCompare(b.label[lang], lang));
  return (
    <Select {...props}>
      <option value="">{t("common.choose")}</option>
      {sorted.map((c) => (
        <option key={c.code} value={c.code}>
          {showCode ? `${c.code} – ${c.label[lang]}` : c.label[lang]}
        </option>
      ))}
    </Select>
  );
}
