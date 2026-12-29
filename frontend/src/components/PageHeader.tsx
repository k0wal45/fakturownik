import type { ReactNode } from "react";
import { Flex, Heading } from "../ui";
import styles from "./PageHeader.module.css";

/** Tytuł strony, a po prawej jej główne akcje. Na telefonie akcje przechodzą pod tytuł. */
export default function PageHeader({ title, children }: { title: ReactNode; children?: ReactNode }) {
  return (
    <Flex align="center" justify="between" wrap className={styles.header}>
      {typeof title === "string" ? <Heading as="h1">{title}</Heading> : title}
      {children}
    </Flex>
  );
}
