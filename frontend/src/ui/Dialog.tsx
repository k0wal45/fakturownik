import { createContext, useContext, useId, type ComponentProps, type ReactNode } from "react";
import { Button, type ButtonProps } from "./Button";
import { Flex } from "./Flex";
import { Slot } from "./Slot";
import { Heading } from "./Text";
import styles from "./Dialog.module.css";

type Context = { open: boolean; onOpenChange: (open: boolean) => void; titleId: string; textId: string };
const DialogContext = createContext<Context | null>(null);

function useDialog() {
  const context = useContext(DialogContext);
  if (!context) throw new Error("Części okna muszą być wewnątrz Dialog.Root");
  return context;
}

type RootProps = { open: boolean; onOpenChange: (open: boolean) => void; children: ReactNode };

/** Okno modalne na natywnym <dialog>: przeglądarka sama trzyma w nim fokus, obsługuje Esc i oddaje fokus po zamknięciu. */
export function Root({ open, onOpenChange, children }: RootProps) {
  const id = useId();
  return (
    <DialogContext value={{ open, onOpenChange, titleId: `${id}-title`, textId: `${id}-text` }}>
      {children}
    </DialogContext>
  );
}

export function Trigger({ onClick, ...props }: ButtonProps) {
  const { onOpenChange } = useDialog();
  return (
    <Button
      aria-haspopup="dialog"
      {...props}
      onClick={(e) => {
        onClick?.(e);
        onOpenChange(true);
      }}
    />
  );
}

const openModal = (dialog: HTMLDialogElement | null) => {
  if (dialog && !dialog.open) dialog.showModal();
};

/** Okno bez Dialog.Description potrzebuje `aria-describedby={undefined}`. */
export function Content({ size, ...props }: ComponentProps<"dialog"> & { size?: "wide" }) {
  const { open, onOpenChange, titleId, textId } = useDialog();
  if (!open) return null;
  return (
    <dialog
      aria-labelledby={titleId}
      aria-describedby={textId}
      {...props}
      ref={openModal}
      className={styles.dialog}
      data-size={size}
      onClose={() => onOpenChange(false)}
    />
  );
}

/** Kolumna z treścią okna. Gdy okno zawiera formularz: `<Dialog.Body asChild><form>`. */
export function Body({ asChild, ...props }: { asChild?: boolean; children: ReactNode }) {
  const Comp = asChild ? Slot : "div";
  return <Comp {...props} className={styles.body} />;
}

export function Title(props: { children: ReactNode }) {
  return <Heading as="h2" id={useDialog().titleId} className={styles.title} {...props} />;
}

export function Description(props: { children: ReactNode }) {
  return <p id={useDialog().textId} {...props} />;
}

export function Actions(props: { children: ReactNode }) {
  return <Flex justify="end" gap={8} wrap {...props} />;
}

export function Close({ onClick, ...props }: ButtonProps) {
  return (
    <Button
      {...props}
      onClick={(e) => {
        onClick?.(e);
        e.currentTarget.closest("dialog")?.close(); // samo usunięcie okna ze strony nie oddałoby fokusu
      }}
    />
  );
}
