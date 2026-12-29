import type { ComponentProps, HTMLAttributes, ReactNode } from "react";
import { cx } from "./cx";
import { Slot } from "./Slot";
import styles from "./Cell.module.css";

type AsChild = { asChild?: boolean };

/** Siatka 12 kolumn, w której komórki stykają się krawędziami jak w druku faktury. */
export function Fields({ asChild, className, ...props }: ComponentProps<"div"> & AsChild) {
  const Comp = asChild ? Slot : "div";
  return <Comp {...props} className={cx(styles.fields, className)} />;
}

export type CellLayout = {
  /** Szerokość w siatce 12 kolumn. */
  span?: 2 | 3 | 4 | 5 | 6 | 8 | 12;
  /** Na telefonie zajmuje pół szerokości zamiast całej. */
  half?: boolean;
};
type CellProps = HTMLAttributes<HTMLElement> & CellLayout & AsChild & { readOnly?: boolean; invalid?: boolean };

export function Cell({ span = 12, half, readOnly, invalid, asChild, className, ...props }: CellProps) {
  const Comp = asChild ? Slot : "div";
  return (
    <Comp
      {...props}
      className={cx(styles.cell, className)}
      data-span={span}
      data-half={half || undefined}
      data-readonly={readOnly || undefined}
      data-invalid={invalid || undefined}
    />
  );
}

/** Nazwa nad wartością. Z zewnątrz można ją wskazać przez [data-part="label"]. */
export function CellLabel({ asChild, className, ...props }: HTMLAttributes<HTMLElement> & AsChild) {
  const Comp = asChild ? Slot : "span";
  return <Comp {...props} className={cx(styles.label, className)} data-part="label" />;
}

export function CellValue({ asChild, className, ...props }: HTMLAttributes<HTMLElement> & AsChild) {
  const Comp = asChild ? Slot : "span";
  return <Comp {...props} className={cx(styles.value, className)} />;
}

/** Przycisk na całą komórkę. */
export function CellAction(props: { span?: CellLayout["span"]; children: ReactNode }) {
  return <Cell {...props} className={styles.action} />;
}
