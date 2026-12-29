import { useCallback, useEffect, useMemo, useState } from "react";
import { api, ApiError, setApiLang } from "./api";
import ErrorMessage from "./components/ErrorMessage";
import Navigation from "./components/navigation/Navigation";
import { initialLang, LangContext, storeLang, translate, type Lang } from "./i18n";
import { currentPlace, usePlace } from "./lib/route";
import LoginPage from "./pages/login/LoginPage";
import Page from "./pages/Page";
import type { Dictionaries } from "./types";
import { Container, Text } from "./ui";
import styles from "./App.module.css";

export default function App() {
  const [lang, setLang] = useState<Lang>(initialLang);
  const [authed, setAuthed] = useState(true);
  // słowniki są pierwszym żądaniem po wejściu: ich brak oznacza, że sesja nie jest jeszcze sprawdzona
  const [dict, setDict] = useState<Dictionaries | null>(null);
  const [error, setError] = useState({ text: "", place: "" });
  const place = usePlace();
  const t = useMemo(() => translate.bind(null, lang), [lang]);

  useEffect(() => {
    setApiLang(lang);
    storeLang(lang);
    document.documentElement.lang = lang;
  }, [lang]);

  const onError = useCallback(
    (e: unknown) => {
      if (e instanceof ApiError && e.status === 401) {
        setAuthed(false);
        return;
      }
      setError({ text: e instanceof Error ? e.message : t("error.unknown"), place: currentPlace() });
    },
    [t],
  );
  const clearError = useCallback(() => setError({ text: "", place: "" }), []);

  useEffect(() => {
    if (!authed || dict) return;
    api.dictionaries().then(setDict, onError);
  }, [authed, dict, onError]);

  async function logout() {
    try {
      await api.logout();
      setAuthed(false);
    } catch (e) {
      onError(e); // sesja może nadal działać, więc nie udajemy wylogowania
    }
  }

  // błąd pokazujemy tylko na stronie, na której wystąpił
  const errorText = error.place === place ? error.text : "";
  if (authed && !dict) {
    return (
      <div className={styles.center}>
        <Text color="muted">{errorText || t("app.loading")}</Text>
      </div>
    );
  }
  return (
    <LangContext value={lang}>
      {!authed || !dict ? (
        <LoginPage onSuccess={() => setAuthed(true)} onLangChange={setLang} />
      ) : (
        <div className={styles.shell}>
          <Navigation place={place} onLangChange={setLang} onLogout={logout} />
          <Container>
            <ErrorMessage messages={[errorText]} />
            <Page place={place} dict={dict} onError={onError} onLoaded={clearError} />
          </Container>
        </div>
      )}
    </LangContext>
  );
}
