import { useLang, useT, type Lang } from "../../i18n";
import { ToggleGroup } from "../../ui";
import { cx } from "../../ui/cx";
import styles from "./LanguageSwitch.module.css";

const LANGS: Lang[] = ["pl", "en"];

type Props = { onChange: (lang: Lang) => void; className?: string };

export default function LanguageSwitch({ onChange, className }: Props) {
  const t = useT();
  const lang = useLang();
  return (
    <ToggleGroup.Root
      className={cx(styles.lang, className)}
      aria-label={t("app.language")}
      value={lang}
      onValueChange={onChange}
    >
      {LANGS.map((l) => (
        <ToggleGroup.Item key={l} value={l} className={styles.item}>
          {l.toUpperCase()}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  );
}
