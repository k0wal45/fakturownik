import type { ComponentProps } from "react";
import { cx } from "./cx";
import styles from "./Callout.module.css";

type Props = ComponentProps<"div"> & { color: "warning" | "danger" | "accent" };

/**
 * Wyróżniony komunikat. Sam tekst staje się akapitem, żeby czytnik ekranu nie łączył go z sąsiednim.
 * Gdy komunikat pojawia się po działaniu użytkownika, dodaj `role="alert"` albo `role="status"`.
 */
export function Callout({ color, className, children, ...props }: Props) {
  return (
    <div {...props} className={cx(styles.callout, className)} data-color={color}>
      {typeof children === "string" ? <p>{children}</p> : children}
    </div>
  );
}
