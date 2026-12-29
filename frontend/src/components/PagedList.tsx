import { useRef, useState, type MouseEvent, type ReactNode } from "react";
import { useT } from "../i18n";
import { Flex, Pagination, Text } from "../ui";

const PAGE_SIZE = 25;

type Props<T> = {
  items: T[];
  /** Zmiana tej wartości (np. innego filtru albo miesiąca) wraca na pierwszą stronę. */
  resetKey?: string;
  /** Tekst pod listą, która mieści się na jednej stronie. */
  status?: string;
  children: (visible: T[]) => ReactNode;
};

/** Dzieli listę na strony. Przyciski stron pojawiają się dopiero, gdy pozycji jest więcej niż PAGE_SIZE. */
export default function PagedList<T>({ items, resetKey = "", status, children }: Props<T>) {
  const t = useT();
  const list = useRef<HTMLDivElement>(null);
  const [chosen, setChosen] = useState(1);
  const [lastKey, setLastKey] = useState(resetKey);
  if (lastKey !== resetKey) {
    setLastKey(resetKey);
    setChosen(1);
  }
  const pageCount = Math.max(1, Math.ceil(items.length / PAGE_SIZE));
  const page = Math.min(chosen, pageCount); // po usunięciu pozycji stron może być mniej
  const before = (page - 1) * PAGE_SIZE;
  const visible = items.slice(before, before + PAGE_SIZE);
  const range = { from: before + 1, to: before + visible.length, all: items.length };
  const text = pageCount > 1 ? t("common.range", range) : status;

  function changePage(next: number, event: MouseEvent) {
    setChosen(next);
    // po kliknięciu myszą widać początek nowej strony; z klawiatury (detail 0) fokus zostaje w widocznym miejscu
    if (event.detail > 0 && list.current && list.current.getBoundingClientRect().top < 0) list.current.scrollIntoView();
  }

  return (
    <Flex ref={list} direction="column" gap={24} className="paged-list">
      {children(visible)}
      {text && (
        <Flex align="center" justify="between" gap={16} wrap>
          <Text as="p" size="medium" color="muted" role="status">
            {text}
          </Text>
          {pageCount > 1 && (
            <Pagination.Root page={page} pageCount={pageCount} onPageChange={changePage}>
              <Pagination.Previous />
              <Pagination.Pages />
              <Pagination.Next />
            </Pagination.Root>
          )}
        </Flex>
      )}
    </Flex>
  );
}
