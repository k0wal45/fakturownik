import type { ComponentProps } from "react";
import { cx } from "./cx";
import { Slot } from "./Slot";
import styles from "./Button.module.css";

export type ButtonProps = ComponentProps<"button"> & {
  /** solid: główna akcja, outline: pozostałe, ghost: w wierszu lub obok tytułu, quiet: ghost mniej widoczny. */
  variant?: "solid" | "outline" | "ghost" | "quiet";
  color?: "accent" | "neutral" | "danger";
  size?: "small" | "medium";
  asChild?: boolean;
};

/** Domyślnie nie wysyła formularza: przycisk wysyłający ma `type="submit"`. */
export function Button({
  variant = "outline",
  color = "accent",
  size = "medium",
  asChild,
  className,
  ...props
}: ButtonProps) {
  const look = {
    className: cx(styles.button, className),
    "data-variant": variant,
    "data-color": color,
    "data-size": size,
  };
  return asChild ? <Slot {...props} {...look} /> : <button type="button" {...props} {...look} />;
}

/** Przycisk z samą ikoną. `label` jest jego nazwą dla czytnika ekranu. */
export function IconButton({ label, className, ...props }: ButtonProps & { label: string }) {
  return <Button color="neutral" aria-label={label} className={cx(styles.icon, className)} {...props} />;
}
