import type { ComponentProps, ReactNode } from "react";
import { cx } from "./cx";
import { Slot } from "./Slot";
import { Heading, Text } from "./Text";

/** Kolumna z treścią strony. Układ elementów w środku zależy od jej szerokości, a nie od szerokości okna. */
export function Container({ className, ...props }: ComponentProps<"main">) {
  return <main {...props} className={cx("container", className)} />;
}

type FlexProps = ComponentProps<"div"> & {
  direction?: "row" | "column";
  align?: "start" | "center" | "end";
  justify?: "between" | "end";
  /** Odstęp w pikselach. */
  gap?: 8 | 10 | 16 | 24 | 32;
  wrap?: boolean;
  asChild?: boolean;
};

export function Flex({ direction, align, justify, gap, wrap, asChild, className, ...props }: FlexProps) {
  const Comp = asChild ? Slot : "div";
  return (
    <Comp
      {...props}
      className={cx("flex", className)}
      data-direction={direction}
      data-align={align}
      data-justify={justify}
      data-gap={gap}
      data-wrap={wrap || undefined}
    />
  );
}

type SectionProps = Omit<ComponentProps<"section">, "title"> & {
  title?: ReactNode;
  /** To, co stoi po prawej stronie tytułu. Wartość false zostawia na to miejsce. */
  aside?: ReactNode;
};

/** Część strony z tytułem nad treścią. */
export function Section({ title, aside, className, children, ...props }: SectionProps) {
  const heading = title && <Heading as="h2">{title}</Heading>;
  return (
    <section {...props} className={cx("section", className)}>
      {aside !== undefined ? (
        <div className="section-head">
          {heading}
          {aside}
        </div>
      ) : (
        heading
      )}
      {children}
    </section>
  );
}

/** Część strony z tytułem i objaśnieniem w lewej kolumnie, a treścią w prawej. */
export function SplitSection({ title, text, children }: { title: string; text?: string; children: ReactNode }) {
  return (
    <section className="split">
      <div className="split-head">
        <Heading as="h2">{title}</Heading>
        {text && (
          <Text as="p" size="medium" color="muted">
            {text}
          </Text>
        )}
      </div>
      <div className="split-body">{children}</div>
    </section>
  );
}
