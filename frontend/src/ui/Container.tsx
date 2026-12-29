import type { ComponentProps } from "react";
import { cx } from "./cx";
import styles from "./Container.module.css";

/** Kolumna z treścią strony. Układ elementów w środku zależy od jej szerokości, a nie od szerokości okna. */
export function Container({ className, ...props }: ComponentProps<"main">) {
  return <main {...props} className={cx(styles.container, className)} />;
}
