import type { ReactNode } from "react";
import { Flex, Text } from "../../ui";
import styles from "./EmptyState.module.css";

/** Zamiast pustej tabeli: dlaczego nic nie widać i co można zrobić. */
export default function EmptyState({ title, text, children }: { title: string; text?: string; children: ReactNode }) {
  return (
    <div className={styles.empty}>
      <strong>{title}</strong>
      {text && (
        <Text as="p" color="muted" className={styles.text}>
          {text}
        </Text>
      )}
      <Flex align="center" gap={8} wrap>
        {children}
      </Flex>
    </div>
  );
}
