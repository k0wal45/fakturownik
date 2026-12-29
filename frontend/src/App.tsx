import { useCallback, useEffect, useMemo, useState } from "react";
import { api, ApiError, setApiLang } from "./api";
import { initialLang, LangContext, storeLang, translate, type Lang, type MessageKey } from "./i18n";
import { useRoute } from "./lib/route";
import Backup from "./pages/Backup";
import Contractors from "./pages/Contractors";
import Costs from "./pages/Costs";
import InvoiceDetail from "./pages/InvoiceDetail";
import InvoiceForm from "./pages/InvoiceForm";
import Invoices from "./pages/Invoices";
import Login from "./pages/Login";
import SellerPage from "./pages/Seller";
import Summary from "./pages/Summary";
import type { Dictionaries, InvoiceView } from "./types";

const NAV: { path: string; label: MessageKey; apart?: boolean }[] = [
  { path: "invoices", label: "nav.invoices" },
  { path: "costs", label: "nav.costs" },
  { path: "summary", label: "nav.summary" },
  { path: "contractors", label: "nav.contractors" },
  { path: "seller", label: "nav.seller", apart: true },
  { path: "backup", label: "nav.backup" },
];
const LANGS: Lang[] = ["pl", "en"];

export default function App() {
  const [lang, setLang] = useState<Lang>(initialLang);
  const [authed, setAuthed] = useState(true);
  // słowniki są pierwszym żądaniem po wejściu: ich brak oznacza, że sesja nie jest jeszcze sprawdzona
  const [dict, setDict] = useState<Dictionaries | null>(null);
  const [error, setError] = useState({ text: "", route: "" });
  const route = useRoute();
  const [section = NAV[0].path, ...rest] = route;
  const place = route.join("/");
  const [menu, setMenu] = useState({ open: false, place });
  if (menu.place !== place) setMenu({ open: false, place }); // przejście na inną stronę zamyka menu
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
      setError({
        text: e instanceof Error ? e.message : t("error.unknown"),
        route: location.hash.replace(/^#\/?/, ""),
      });
    },
    [t],
  );
  const clearError = useCallback(() => setError({ text: "", route: "" }), []);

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

  const languageSwitch = (
    <div className="lang" role="group" aria-label={t("app.language")}>
      {LANGS.map((l) => (
        <button key={l} type="button" aria-pressed={lang === l} onClick={() => setLang(l)}>
          {l.toUpperCase()}
        </button>
      ))}
    </div>
  );

  // błąd pokazujemy tylko na stronie, na której wystąpił
  const errorText = error.route === place ? error.text : "";
  if (authed && !dict) return <div className="center muted">{errorText || t("app.loading")}</div>;
  return (
    <LangContext value={lang}>
      {!authed || !dict ? (
        <Login onSuccess={() => setAuthed(true)} languageSwitch={languageSwitch} />
      ) : (
        <div className="shell">
          <header className="menu">
            <div className="menu-bar">
              <a className="logo" href="#/invoices">
                Fakturownik
              </a>
              <button
                type="button"
                className="menu-toggle"
                aria-expanded={menu.open}
                aria-controls="menu-links"
                onClick={() => setMenu({ open: !menu.open, place })}
              >
                {t("app.menu")}
              </button>
            </div>
            <div id="menu-links" className={menu.open ? "menu-links open" : "menu-links"}>
              <nav aria-label={t("app.menu")}>
                {NAV.map((n) => (
                  <a
                    key={n.path}
                    className={n.apart ? "apart" : undefined}
                    href={`#/${n.path}`}
                    aria-current={section === n.path ? "page" : undefined}
                    onClick={() => setMenu({ open: false, place })}
                  >
                    {t(n.label)}
                  </a>
                ))}
              </nav>
              <div className="menu-foot">
                {languageSwitch}
                <button type="button" className="logout" onClick={logout}>
                  {t("app.logout")}
                </button>
              </div>
            </div>
          </header>
          <main className="content">
            {errorText && (
              <div className="alert" role="alert">
                {errorText}
              </div>
            )}
            {section === "invoices" && <InvoicePages rest={rest} dict={dict} onError={onError} />}
            {section === "costs" && <Costs onError={onError} onLoaded={clearError} />}
            {section === "summary" && <Summary onError={onError} onLoaded={clearError} />}
            {section === "contractors" && <Contractors dict={dict} onError={onError} />}
            {section === "seller" && <SellerPage dict={dict} onError={onError} />}
            {section === "backup" && <Backup ksefEnv={dict.ksef.env} onError={onError} />}
          </main>
        </div>
      )}
    </LangContext>
  );
}

/** Adresy: invoices, invoices/new, invoices/{id}, invoices/{id}/edit. */
function InvoicePages({ rest, dict, onError }: { rest: string[]; dict: Dictionaries; onError: (e: unknown) => void }) {
  const [first, second] = rest;
  const [issued, setIssued] = useState<InvoiceView>();
  const form = { dict, onIssued: setIssued, onError };
  if (first === "new") return <InvoiceForm key="new" id={0} {...form} />;
  if (!first || !/^\d+$/.test(first)) return <Invoices onError={onError} />;
  if (second === "edit") return <InvoiceForm key={first} id={Number(first)} {...form} />;
  const id = Number(first);
  const notices = issued?.id === id ? issued.warnings : [];
  return <InvoiceDetail key={first} id={id} dict={dict} notices={notices} onError={onError} />;
}
