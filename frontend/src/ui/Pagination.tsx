import { createContext, useContext, type ComponentProps, type MouseEvent } from "react";
import { useT } from "../i18n";
import { Button, IconButton } from "./Button";
import { NextIcon, PreviousIcon } from "./icons";
import styles from "./Pagination.module.css";

type Context = {
  /** Numer strony od 1. */
  page: number;
  pageCount: number;
  onPageChange: (page: number, event: MouseEvent) => void;
};
const PaginationContext = createContext<Context | null>(null);

function usePagination() {
  const context = useContext(PaginationContext);
  if (!context) throw new Error("Części stronicowania muszą być wewnątrz Pagination.Root");
  return context;
}

export function Root({ page, pageCount, onPageChange, ...props }: ComponentProps<"nav"> & Context) {
  const t = useT();
  return (
    <PaginationContext value={{ page, pageCount, onPageChange }}>
      <nav aria-label={t("common.pages")} {...props} className={styles.pagination} />
    </PaginationContext>
  );
}

export function Previous() {
  return <Arrow step={-1} />;
}

export function Next() {
  return <Arrow step={1} />;
}

/** aria-disabled zamiast disabled: na skrajnej stronie strzałka nie gubi fokusu. */
function Arrow({ step }: { step: -1 | 1 }) {
  const t = useT();
  const { page, pageCount, onPageChange } = usePagination();
  const to = page + step;
  const possible = to >= 1 && to <= pageCount;
  return (
    <IconButton
      label={t(step < 0 ? "common.prevPage" : "common.nextPage")}
      className={styles.item}
      aria-disabled={!possible}
      onClick={(e) => possible && onPageChange(to, e)}
    >
      {step < 0 ? <PreviousIcon /> : <NextIcon />}
    </IconButton>
  );
}

/** Numery stron. Przy wielu stronach zostają skrajne i sąsiednie, np. 1 … 4 … 9. */
export function Pages() {
  const t = useT();
  const { page, pageCount, onPageChange } = usePagination();
  const numbers = visiblePages(page, pageCount);
  return numbers.flatMap((n, i) => [
    i > 0 && n - numbers[i - 1] > 1 && (
      <span key={`gap-${n}`} className={styles.gap} aria-hidden="true">
        …
      </span>
    ),
    <Button
      key={n}
      color="neutral"
      className={styles.item}
      aria-label={t("common.page", { n })}
      aria-current={n === page ? "page" : undefined}
      onClick={(e) => onPageChange(n, e)}
    >
      {n}
    </Button>,
  ]);
}

/** Najwyżej 5 miejsc razem z przerwami, żeby numery i strzałki zmieściły się na telefonie w jednym wierszu. */
function visiblePages(page: number, count: number): number[] {
  if (count <= 5) return Array.from({ length: count }, (_, i) => i + 1);
  if (page <= 3) return [1, 2, 3, count];
  if (page >= count - 2) return [1, count - 2, count - 1, count];
  return [1, page, count];
}
