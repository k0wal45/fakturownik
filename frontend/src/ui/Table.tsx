import { createContext, useContext, type ComponentProps } from "react";
import { cx } from "./cx";
import styles from "./Table.module.css";

/** Czy wiersze zmieniają się na telefonie w karty. Wtedy każda część tabeli wpisuje swoją rolę wprost. */
const CardsContext = createContext(false);

/** Po zmianie `display` przeglądarka przestaje podawać tabelę czytnikowi ekranu, a role to naprawiają. */
function useRole(role: string) {
  return useContext(CardsContext) ? role : undefined;
}

export function Root({ cards = false, ...props }: ComponentProps<"table"> & { cards?: boolean }) {
  return (
    <CardsContext value={cards}>
      <table
        role={cards ? "table" : undefined}
        {...props}
        className={cx(styles.table, cards && styles.cards, props.className)}
      />
    </CardsContext>
  );
}

export function Header(props: ComponentProps<"thead">) {
  return <thead role={useRole("rowgroup")} {...props} />;
}

export function Body(props: ComponentProps<"tbody">) {
  return <tbody role={useRole("rowgroup")} {...props} />;
}

export function Footer(props: ComponentProps<"tfoot">) {
  return <tfoot role={useRole("rowgroup")} {...props} />;
}

export function Row({ selected, ...props }: ComponentProps<"tr"> & { selected?: boolean }) {
  return <tr role={useRole("row")} data-state={selected ? "selected" : undefined} {...props} />;
}

/** end: liczby i przyciski przy prawej krawędzi. */
type Justify = { justify?: "end" };

export function ColumnHeaderCell({ justify, ...props }: ComponentProps<"th"> & Justify) {
  return <th role={useRole("columnheader")} scope="col" data-justify={justify} {...props} />;
}

export function RowHeaderCell(props: ComponentProps<"th">) {
  return <th role={useRole("rowheader")} scope="row" {...props} />;
}

export function Cell({ justify, ...props }: ComponentProps<"td"> & Justify) {
  return <td role={useRole("cell")} data-justify={justify} {...props} />;
}

/** Komórka z przyciskami wiersza, przy prawej krawędzi. */
export function ActionsCell({ className, ...props }: ComponentProps<"td">) {
  return <Cell {...props} className={cx(styles.actions, className)} />;
}

/**
 * Ramka, w której przewija się szeroka tabela, żeby nie przewijała się cała strona.
 * Tabela bez przycisków i linków w środku potrzebuje `label`: wtedy da się ją przewinąć klawiaturą.
 */
export function ScrollArea({ label, ...props }: ComponentProps<"div"> & { label?: string }) {
  const focusable = label ? { role: "region", "aria-label": label, tabIndex: 0 } : undefined;
  return <div {...focusable} {...props} className={styles.scroll} />;
}
