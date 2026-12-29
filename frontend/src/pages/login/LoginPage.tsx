import LanguageSwitch from "../../components/navigation/LanguageSwitch";
import type { Lang } from "../../i18n";
import { Heading } from "../../ui";
import LoginForm from "./LoginForm";
import styles from "./LoginPage.module.css";

type Props = { onSuccess: () => void; onLangChange: (lang: Lang) => void };

export default function LoginPage({ onSuccess, onLangChange }: Props) {
  return (
    <div className={styles.page}>
      <LanguageSwitch onChange={onLangChange} className={styles.lang} />
      <main className={styles.box}>
        <Heading as="h1">Fakturownik</Heading>
        <LoginForm onSuccess={onSuccess} />
      </main>
    </div>
  );
}
