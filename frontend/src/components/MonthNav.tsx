import { useLang, useT } from "../i18n";
import { shiftMonth } from "../lib/dates";
import { IconButton, Input } from "../ui";
import { CalendarIcon, NextIcon, PreviousIcon } from "../ui/icons";
import styles from "./MonthNav.module.css";

type Props = { month: string; onChange: (month: string) => void };

/** Wybór miesiąca (RRRR-MM): strzałki albo kalendarz przeglądarki. */
export default function MonthNav({ month, onChange }: Props) {
  const t = useT();
  const lang = useLang();
  const [year, monthIndex] = month.split("-").map(Number);
  const monthLabel = new Date(year, monthIndex - 1, 1).toLocaleDateString(lang === "en" ? "en-GB" : "pl-PL", {
    month: "long",
    year: "numeric",
  });

  return (
    <div className={styles.nav} role="group" aria-label={t("invoices.month")}>
      <IconButton label={t("common.prevMonth")} onClick={() => onChange(shiftMonth(month, -1))}>
        <PreviousIcon />
      </IconButton>
      <label className={styles.picker}>
        <span className={styles.name}>{monthLabel}</span>
        <CalendarIcon />
        <Input
          type="month"
          value={month}
          onChange={(e) => e.target.value && onChange(e.target.value)}
          aria-label={t("common.pickMonth")}
        />
      </label>
      <IconButton label={t("common.nextMonth")} onClick={() => onChange(shiftMonth(month, 1))}>
        <NextIcon />
      </IconButton>
    </div>
  );
}
