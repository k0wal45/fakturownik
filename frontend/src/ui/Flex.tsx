import type { ComponentProps } from "react";
import { cx } from "./cx";
import { Slot } from "./Slot";
import styles from "./Flex.module.css";

type Props = ComponentProps<"div"> & {
  direction?: "row" | "column";
  /** W kolumnie „start” zachowuje szerokość przycisków i odnośników, a reszta zajmuje całą. */
  align?: "start" | "center" | "end";
  justify?: "between" | "end";
  /** Odstęp w pikselach. */
  gap?: 8 | 10 | 16 | 24 | 32;
  wrap?: boolean;
  asChild?: boolean;
};

export function Flex({ direction, align, justify, gap, wrap, asChild, className, ...props }: Props) {
  const Comp = asChild ? Slot : "div";
  return (
    <Comp
      {...props}
      className={cx(styles.flex, className)}
      data-direction={direction}
      data-align={align}
      data-justify={justify}
      data-gap={gap}
      data-wrap={wrap || undefined}
    />
  );
}
