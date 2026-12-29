import { useT, type MessageKey } from "../../i18n";
import { cx } from "../../ui/cx";

/** Codzienna praca, a po odstępie ustawienia. */
const LINKS: { path: string; label: MessageKey; apart?: boolean }[] = [
  { path: "invoices", label: "nav.invoices" },
  { path: "costs", label: "nav.costs" },
  { path: "summary", label: "nav.summary" },
  { path: "contractors", label: "nav.contractors" },
  { path: "seller", label: "nav.seller", apart: true },
  { path: "backup", label: "nav.backup" },
];

type Props = { current: string; onNavigate: () => void };

export default function NavigationLinks({ current, onNavigate }: Props) {
  const t = useT();
  return (
    <nav aria-label={t("app.menu")}>
      {LINKS.map(({ path, label, apart }) => (
        <a
          key={path}
          className={cx("menu-link", apart && "apart")}
          href={`#/${path}`}
          aria-current={current === path ? "page" : undefined}
          onClick={onNavigate}
        >
          {t(label)}
        </a>
      ))}
    </nav>
  );
}
