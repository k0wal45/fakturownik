import { useT } from "../../i18n";
import { Button } from "../../ui";
import styles from "./LogoutButton.module.css";

export default function LogoutButton({ onLogout }: { onLogout: () => void }) {
  const t = useT();
  return (
    <Button variant="quiet" color="neutral" className={styles.logout} onClick={onLogout}>
      {t("app.logout")}
    </Button>
  );
}
