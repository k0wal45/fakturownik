import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { expect, test, vi } from "vitest";
import { Button, Callout, Dialog, Field, Input, Pagination, Table, ToggleGroup } from ".";
import styles from "./Button.module.css";

test("Button nie wysyła formularza, dopóki nie ma type=submit", async () => {
  const send = vi.fn((e: { preventDefault: () => void }) => e.preventDefault());
  render(
    <form onSubmit={send}>
      <Button>Anuluj</Button>
      <Button type="submit">Zapisz</Button>
    </form>,
  );
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "Anuluj" }));
  expect(send).not.toHaveBeenCalled();
  await user.click(screen.getByRole("button", { name: "Zapisz" }));
  expect(send).toHaveBeenCalledOnce();
});

test("asChild oddaje wygląd i zdarzenia dziecku", async () => {
  const order: string[] = [];
  render(
    <Button asChild variant="solid" className="a" onClick={() => order.push("przycisk")}>
      <a href="#/x" className="b" onClick={() => order.push("link")}>
        Pobierz
      </a>
    </Button>,
  );
  const link = screen.getByRole("link", { name: "Pobierz" });
  expect(screen.queryByRole("button")).not.toBeInTheDocument();
  expect(link).toHaveClass(styles.button, "a", "b");
  expect(link).toHaveAttribute("data-variant", "solid");
  expect(link).not.toHaveAttribute("type");
  await userEvent.click(link);
  expect(order).toEqual(["link", "przycisk"]);
});

test("tabela układana w karty ma role wpisane wprost", () => {
  const table = (cards: boolean) => (
    <Table.Root cards={cards}>
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeaderCell>Nazwa</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell justify="end">Kwota</Table.ColumnHeaderCell>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        <Table.Row selected>
          <Table.RowHeaderCell>Papier</Table.RowHeaderCell>
          <Table.Cell justify="end">10,00</Table.Cell>
        </Table.Row>
      </Table.Body>
    </Table.Root>
  );
  const { container, rerender } = render(table(true));
  // display: grid odbiera znacznikom tabeli ich znaczenie, a role je przywracają
  const roles = () =>
    [...container.querySelectorAll("table, thead, tbody, tr, th, td")].map((e) => e.getAttribute("role"));
  expect(roles()).toEqual([
    "table",
    "rowgroup",
    "row",
    "columnheader",
    "columnheader",
    "rowgroup",
    "row",
    "rowheader",
    "cell",
  ]);
  expect(screen.getByRole("row", { name: /Papier/ })).toHaveAttribute("data-state", "selected");
  expect(screen.getByRole("cell")).toHaveAttribute("data-justify", "end");
  rerender(table(false));
  expect(roles().every((role) => role === null)).toBe(true);
});

test("sąsiednie komunikaty są osobnymi akapitami", () => {
  render(
    <>
      <Callout color="warning">Pierwszy</Callout>
      <Callout color="warning">Drugi</Callout>
    </>,
  );
  expect(screen.getAllByRole("paragraph").map((p) => p.textContent)).toEqual(["Pierwszy", "Drugi"]);
});

test("Field łączy pole z etykietą, podpowiedzią i błędem", () => {
  render(
    <Field label="Kwota" hint="Z groszami" error="Podaj kwotę" optional>
      <Input />
    </Field>,
  );
  const input = screen.getByLabelText("Kwota"); // „(opcjonalnie)” nie należy do nazwy pola
  expect(input).toBeInvalid();
  expect(input).toHaveAccessibleDescription(/Podaj kwotę/);
});

test("okno ma nazwę i opis, a Close je zamyka", async () => {
  function Example() {
    const [open, setOpen] = useState(false);
    return (
      <Dialog.Root open={open} onOpenChange={setOpen}>
        <Dialog.Trigger>Usuń</Dialog.Trigger>
        <Dialog.Content>
          <Dialog.Title>Usunąć fakturę?</Dialog.Title>
          <Dialog.Description>Nie da się tego cofnąć.</Dialog.Description>
          <Dialog.Close>Anuluj</Dialog.Close>
        </Dialog.Content>
      </Dialog.Root>
    );
  }
  const user = userEvent.setup();
  render(<Example />);
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Usuń" }));
  const dialog = screen.getByRole("dialog", { name: "Usunąć fakturę?" });
  expect(dialog).toHaveAccessibleDescription("Nie da się tego cofnąć.");
  await user.click(within(dialog).getByRole("button", { name: "Anuluj" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

test("ToggleGroup zaznacza wybrany przycisk", async () => {
  const change = vi.fn();
  render(
    <ToggleGroup.Root aria-label="Język" value="pl" onValueChange={change}>
      <ToggleGroup.Item value="pl">PL</ToggleGroup.Item>
      <ToggleGroup.Item value="en">EN</ToggleGroup.Item>
    </ToggleGroup.Root>,
  );
  const group = within(screen.getByRole("group", { name: "Język" }));
  expect(group.getByRole("button", { pressed: true })).toHaveTextContent("PL");
  await userEvent.click(group.getByRole("button", { name: "EN" }));
  expect(change).toHaveBeenCalledWith("en");
});

test.each([
  [1, 1, "1"],
  [3, 5, "1 2 3 4 5"],
  [1, 9, "1 2 3 … 9"],
  [3, 9, "1 2 3 … 9"],
  [5, 9, "1 … 5 … 9"],
  [7, 9, "1 … 7 8 9"],
  [9, 9, "1 … 7 8 9"],
])("strona %i z %i: %s", (page, pageCount, expected) => {
  render(
    <Pagination.Root page={page} pageCount={pageCount} onPageChange={() => {}}>
      <Pagination.Pages />
    </Pagination.Root>,
  );
  const nav = screen.getByRole("navigation");
  expect([...nav.children].map((e) => e.textContent).join(" ")).toBe(expected);
  expect(within(nav).getByRole("button", { current: "page" })).toHaveTextContent(String(page));
});
