import LanguageSwitch from "../../components/navigation/LanguageSwitch";
import type { Lang } from "../../i18n";
import { Heading } from "../../ui";
import LoginForm from "./LoginForm";

type Props = { onSuccess: () => void; onLangChange: (lang: Lang) => void };

export default function LoginPage({ onSuccess, onLangChange }: Props) {
  return (
    <div className="login-page">
      <LanguageSwitch onChange={onLangChange} />
      <main className="login">
        <Heading as="h1">Fakturownik</Heading>
        <LoginForm onSuccess={onSuccess} />
      </main>
    </div>
  );
}
