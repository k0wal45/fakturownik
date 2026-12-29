import { useT } from "../../i18n";
import { Button } from "../../ui";

type Props = { open: boolean; onOpenChange: (open: boolean) => void; controls: string };

/** Nazwa aplikacji i przycisk „Menu”, widoczny tylko w wąskim oknie. */
export default function NavigationBar({ open, onOpenChange, controls }: Props) {
  const t = useT();
  return (
    <div className="menu-bar">
      <a className="logo" href="#/invoices">
        Fakturownik
      </a>
      <Button
        color="neutral"
        className="menu-toggle"
        aria-expanded={open}
        aria-controls={controls}
        onClick={() => onOpenChange(!open)}
      >
        {t("app.menu")}
      </Button>
    </div>
  );
}
