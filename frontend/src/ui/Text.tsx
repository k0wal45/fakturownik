import type { ComponentProps, HTMLAttributes } from "react";
import { cx } from "./cx";
import { Slot } from "./Slot";

type TextProps = HTMLAttributes<HTMLElement> & {
  as?: "span" | "p" | "strong";
  /** Bez rozmiaru dziedziczy pismo z otoczenia. */
  size?: "small" | "medium" | "large";
  color?: "muted" | "accent" | "danger";
  weight?: "bold";
  asChild?: boolean;
};

export function Text({ as: Tag = "span", size, color, weight, asChild, className, ...props }: TextProps) {
  const Comp = asChild ? Slot : Tag;
  return <Comp {...props} className={cx("text", className)} data-size={size} data-color={color} data-weight={weight} />;
}

export function Heading({ as: Tag, className, ...props }: ComponentProps<"h1"> & { as: "h1" | "h2" | "h3" }) {
  return <Tag {...props} className={cx("heading", className)} />;
}

type LinkProps = ComponentProps<"a"> & {
  /** Osobny odnośnik, a nie słowo w zdaniu: na telefonie ma wysokość wygodną dla palca. */
  standalone?: boolean;
  weight?: "bold";
  /** Otwiera się w nowej karcie. */
  external?: boolean;
};

export function Link({ standalone, weight, external, className, ...props }: LinkProps) {
  return (
    <a
      {...(external && { target: "_blank", rel: "noreferrer" })}
      {...props}
      className={cx("link", standalone && "standalone", className)}
      data-weight={weight}
    />
  );
}

/** Tekst tylko dla czytnika ekranu. */
export function VisuallyHidden({ asChild, ...props }: ComponentProps<"span"> & { asChild?: boolean }) {
  const Comp = asChild ? Slot : "span";
  return <Comp {...props} className="visually-hidden" />;
}
