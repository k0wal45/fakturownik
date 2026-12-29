import { useLang, useT } from "../i18n";
import { shiftMonth } from "../lib/dates";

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
    <div className="month-nav">
      <button aria-label={t("common.prevMonth")} onClick={() => onChange(shiftMonth(month, -1))}>
        ‹
      </button>
      <label className="month-picker">
        <span className="month-name">{monthLabel}</span>
        <input
          type="month"
          value={month}
          onChange={(e) => e.target.value && onChange(e.target.value)}
          aria-label={t("common.pickMonth")}
        />
      </label>
      <button aria-label={t("common.nextMonth")} onClick={() => onChange(shiftMonth(month, 1))}>
        ›
      </button>
    </div>
  );
}
