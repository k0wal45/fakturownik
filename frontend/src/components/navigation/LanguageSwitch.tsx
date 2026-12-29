import { useLang, useT, type Lang } from "../../i18n";
import { ToggleGroup } from "../../ui";

const LANGS: Lang[] = ["pl", "en"];

export default function LanguageSwitch({ onChange }: { onChange: (lang: Lang) => void }) {
  const t = useT();
  const lang = useLang();
  return (
    <ToggleGroup.Root className="lang" aria-label={t("app.language")} value={lang} onValueChange={onChange}>
      {LANGS.map((l) => (
        <ToggleGroup.Item key={l} value={l}>
          {l.toUpperCase()}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  );
}
