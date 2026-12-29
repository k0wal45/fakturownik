import type { ComponentProps } from "react";
import { Cell, CellLabel, CellValue, Fields } from "./Cell";

/** Dane tylko do odczytu w tej samej siatce co pola: nazwa i pod nią wartość. */
export function Root(props: ComponentProps<"dl">) {
  return (
    <Fields asChild>
      <dl {...props} />
    </Fields>
  );
}

export function Item(props: Pick<ComponentProps<typeof Cell>, "span" | "half" | "children">) {
  return <Cell {...props} readOnly />;
}

export function Label(props: ComponentProps<"dt">) {
  return (
    <CellLabel asChild>
      <dt {...props} />
    </CellLabel>
  );
}

export function Value(props: ComponentProps<"dd">) {
  return (
    <CellValue asChild>
      <dd {...props} />
    </CellValue>
  );
}
