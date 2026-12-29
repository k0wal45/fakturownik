import type { ComponentProps, ReactNode } from "react";
import { cx } from "./cx";
import { Flex } from "./Flex";
import { Heading, Text } from "./Text";
import styles from "./Section.module.css";

type SectionProps = Omit<ComponentProps<"section">, "title"> & {
  title?: ReactNode;
  /** To, co stoi po prawej stronie tytułu. Wartość false zostawia na to miejsce. */
  aside?: ReactNode;
};

/** Część strony z tytułem nad treścią. */
export function Section({ title, aside, className, children, ...props }: SectionProps) {
  const heading = title && <Heading as="h2">{title}</Heading>;
  return (
    <section {...props} className={cx(styles.section, className)}>
      {aside !== undefined ? (
        <div className={styles.head}>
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
    <section className={styles.split}>
      <div className={styles.splitHead}>
        <Heading as="h2">{title}</Heading>
        {text && (
          <Text as="p" size="medium" color="muted" className={styles.splitText}>
            {text}
          </Text>
        )}
      </div>
      <Flex direction="column" align="start" gap={16} className={styles.splitBody}>
        {children}
      </Flex>
    </section>
  );
}
