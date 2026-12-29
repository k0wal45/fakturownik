import type { ComponentProps } from "react";
import { cx } from "./cx";
import { Cell } from "./Field";

/** Dane tylko do odczytu w tej samej siatce co pola: nazwa i pod nią wartość. */
export function Root(props: ComponentProps<"dl">) {
  return <dl {...props} className="fields" />;
}

export function Item(props: Pick<ComponentProps<typeof Cell>, "span" | "half" | "children">) {
  return <Cell {...props} readOnly />;
}

export function Label(props: ComponentProps<"dt">) {
  return <dt {...props} className="cell-label" />;
}

export function Value({ className, ...props }: ComponentProps<"dd">) {
  return <dd {...props} className={cx("cell-value", className)} />;
}
