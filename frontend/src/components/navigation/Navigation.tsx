import { useState } from "react";
import type { Lang } from "../../i18n";
import LanguageSwitch from "./LanguageSwitch";
import LogoutButton from "./LogoutButton";
import NavigationBar from "./NavigationBar";
import NavigationLinks from "./NavigationLinks";
import styles from "./Navigation.module.css";

type Props = {
  /** Adres strony bez #/, np. "invoices/7/edit". */
  place: string;
  onLangChange: (lang: Lang) => void;
  onLogout: () => void;
};

const LINKS_ID = "menu-links";

/** Menu: na komputerze stoi po lewej, a w wąskim oknie jest paskiem, który rozwija przycisk „Menu”. */
export default function Navigation({ place, onLangChange, onLogout }: Props) {
  const [menu, setMenu] = useState({ open: false, place });
  if (menu.place !== place) setMenu({ open: false, place }); // przejście na inną stronę zamyka menu
  const setOpen = (open: boolean) => setMenu({ open, place });

  return (
    <header className={styles.menu}>
      <NavigationBar open={menu.open} onOpenChange={setOpen} controls={LINKS_ID} />
      <div id={LINKS_ID} className={styles.links} data-state={menu.open ? "open" : "closed"}>
        <NavigationLinks current={place.split("/")[0]} onNavigate={() => setOpen(false)} />
        <div className={styles.foot}>
          <LanguageSwitch onChange={onLangChange} />
          <LogoutButton onLogout={onLogout} />
        </div>
      </div>
    </header>
  );
}
