import { useT } from "../../i18n";
import { Button } from "../../ui";

export default function LogoutButton({ onLogout }: { onLogout: () => void }) {
  const t = useT();
  return (
    <Button variant="quiet" color="neutral" className="logout" onClick={onLogout}>
      {t("app.logout")}
    </Button>
  );
}
