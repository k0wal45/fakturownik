import { useState, type FormEvent, type ReactNode } from "react";
import { api } from "../api";
import Field from "../components/Field";
import { useT } from "../i18n";

export default function Login({ onSuccess, languageSwitch }: { onSuccess: () => void; languageSwitch: ReactNode }) {
  const t = useT();
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setVisible(false); // odsłoniętego hasła przeglądarka mogłaby nie rozpoznać albo zapamiętać jako zwykły tekst
    setError("");
    try {
      await api.login(password);
      onSuccess();
    } catch (err) {
      setError(err instanceof Error ? err.message : t("error.unknown"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="login-page">
      {languageSwitch}
      <main className="login">
        <h1>Fakturownik</h1>
        <form onSubmit={submit}>
          <div className="fields">
            <Field label={t("login.password")}>
              {(p) => (
                <span className="with-icon">
                  <input
                    {...p}
                    type={visible ? "text" : "password"}
                    autoComplete="current-password"
                    autoCapitalize="none"
                    spellCheck={false}
                    autoFocus
                    required
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                  />
                  <button type="button" className="small" onClick={() => setVisible(!visible)}>
                    {t(visible ? "login.hide" : "login.show")}
                  </button>
                </span>
              )}
            </Field>
          </div>
          {error && (
            <div className="alert" role="alert">
              {error}
            </div>
          )}
          <button className="primary" disabled={busy || !password}>
            {busy ? t("login.busy") : t("login.submit")}
          </button>
        </form>
      </main>
    </div>
  );
}
