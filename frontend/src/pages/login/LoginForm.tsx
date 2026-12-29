import { useState, type FormEvent } from "react";
import { api } from "../../api";
import ErrorMessage from "../../components/ErrorMessage";
import { useT } from "../../i18n";
import { Button, Field, Fields, Flex, Input } from "../../ui";
import styles from "./LoginForm.module.css";

export default function LoginForm({ onSuccess }: { onSuccess: () => void }) {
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
    <Flex asChild direction="column" gap={24} className={styles.form}>
      <form onSubmit={submit}>
        <Fields>
          <Field label={t("login.password")}>
            <Flex align="center" gap={8}>
              <Input
                type={visible ? "text" : "password"}
                autoComplete="current-password"
                autoCapitalize="none"
                spellCheck={false}
                autoFocus
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
              <Button variant="ghost" size="small" className={styles.reveal} onClick={() => setVisible(!visible)}>
                {t(visible ? "login.hide" : "login.show")}
              </Button>
            </Flex>
          </Field>
        </Fields>
        <ErrorMessage messages={[error]} />
        <Button type="submit" variant="solid" disabled={busy || !password}>
          {busy ? t("login.busy") : t("login.submit")}
        </Button>
      </form>
    </Flex>
  );
}
