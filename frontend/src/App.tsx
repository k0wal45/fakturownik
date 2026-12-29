import { useCallback, useEffect, useMemo, useState } from "react";
import { api, ApiError, setApiLang } from "./api";
import { initialLang, LangContext, storeLang, translate, type Lang, type MessageKey } from "./i18n";
import { todayISO } from "./lib/dates";
import { useRoute } from "./lib/route";
import Costs from "./pages/Costs";
import Login from "./pages/Login";

const NAV: { path: string; label: MessageKey }[] = [{ path: "costs", label: "nav.costs" }];

export default function App() {
  const [lang, setLang] = useState<Lang>(initialLang);
  // null = jeszcze nie wiemy, czy sesja jest ważna
  const [authed, setAuthed] = useState<boolean | null>(null);
  const [error, setError] = useState("");
  const [section = NAV[0].path] = useRoute();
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
      setError(e instanceof Error ? e.message : t("error.unknown"));
    },
    [t],
  );
  const clearError = useCallback(() => setError(""), []);

  useEffect(() => {
    if (authed !== null) return;
    api.costs(todayISO().slice(0, 7)).then(
      () => setAuthed(true),
      (e: unknown) => {
        setAuthed(false);
        onError(e);
      },
    );
  }, [authed, onError]);

  async function logout() {
    try {
      await api.logout();
    } finally {
      setAuthed(false);
    }
  }

  const languageSwitch = (
    <select
      className="lang"
      aria-label={t("app.language")}
      value={lang}
      onChange={(e) => setLang(e.target.value === "en" ? "en" : "pl")}
    >
      <option value="pl">PL</option>
      <option value="en">EN</option>
    </select>
  );

  if (authed === null) return <div className="center muted">{t("app.loading")}</div>;
  return (
    <LangContext value={lang}>
      {!authed ? (
        <Login onSuccess={() => setAuthed(true)} languageSwitch={languageSwitch} />
      ) : (
        <div className="page">
          <header className="topbar">
            <nav aria-label={t("app.menu")}>
              {NAV.map((n) => (
                <a key={n.path} href={`#/${n.path}`} aria-current={section === n.path ? "page" : undefined}>
                  {t(n.label)}
                </a>
              ))}
            </nav>
            <div className="topbar-side">
              {languageSwitch}
              <button className="link" onClick={logout}>
                {t("app.logout")}
              </button>
            </div>
          </header>
          {error && (
            <div className="alert" role="alert">
              {error}
            </div>
          )}
          {section === "costs" && <Costs onError={onError} onLoaded={clearError} />}
        </div>
      )}
    </LangContext>
  );
}
