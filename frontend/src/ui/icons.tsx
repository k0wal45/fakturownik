import styles from "./icons.module.css";

/** Małe ikony 18×18 rysowane kolorem tekstu. Są ozdobą, więc czytnik ekranu je pomija. */
function icon(path: string) {
  return function Icon() {
    return (
      <svg className={styles.icon} aria-hidden="true" width="18" height="18" viewBox="0 0 18 18">
        <path d={path} />
      </svg>
    );
  };
}

export const CalendarIcon = icon("M2.5 4h13v11.5h-13zM2.5 7.5h13M6 2v3.5M12 2v3.5");
export const PreviousIcon = icon("M11 3.5L5.5 9l5.5 5.5");
export const NextIcon = icon("M7 3.5L12.5 9L7 14.5");
export const SearchIcon = icon("M13 8a5 5 0 1 1-10 0a5 5 0 1 1 10 0M11.8 11.8L16 16");
