import { createContext, useContext, useId, type ComponentProps, type ReactNode } from "react";
import { useT } from "../i18n";
import { Cell, CellLabel, type CellLayout } from "./Cell";
import { cx } from "./cx";
import { Text } from "./Text";
import styles from "./Field.module.css";

type ControlProps = { id: string; "aria-invalid": boolean; "aria-describedby": string | undefined };
/** Field podaje tędy swojemu polu id, stan błędu i opis, więc nie trzeba ich przepisywać przy każdym polu. */
const ControlContext = createContext<ControlProps | undefined>(undefined);

export function Input(props: ComponentProps<"input">) {
  return <input {...useContext(ControlContext)} {...props} />;
}

export function Select(props: ComponentProps<"select">) {
  return <select {...useContext(ControlContext)} {...props} />;
}

export type LabelProps = { label: string; error?: string; hint?: string; optional?: boolean };

/** Etykieta, dopisek „(opcjonalnie)” i podpowiedź albo błąd, połączone z polem przez id. */
export function useLabel({ label, error, hint, optional }: LabelProps, describedBy?: string) {
  const t = useT();
  const id = useId();
  const text = error || hint;
  const described = [optional && `${id}-optional`, text && `${id}-note`, describedBy].filter(Boolean).join(" ");
  const control: ControlProps = {
    id,
    "aria-invalid": Boolean(error),
    "aria-describedby": described || undefined,
  };
  const title = (
    <>
      <label htmlFor={id}>{label}</label>
      {optional && <span id={`${id}-optional`}> ({t("common.optional")})</span>}
    </>
  );
  return { control, title, note: text && <Note id={`${id}-note`} text={text} error={Boolean(error)} /> };
}

/** Podpowiedź albo błąd pod polem. Z zewnątrz można go wskazać przez [data-part="note"]. */
function Note({ id, text, error }: { id: string; text: string; error: boolean }) {
  return (
    <Text id={id} size={error ? "medium" : "small"} color={error ? "danger" : "muted"} data-part="note">
      {text}
    </Text>
  );
}

type FieldProps = LabelProps &
  CellLayout & {
    /** Id opisu, który leży poza komórką. */
    describedBy?: string;
    className?: string;
    /** Jedno pole (Input albo Select) i ewentualne dodatki. */
    children: ReactNode;
  };

/** Komórka z polem: etykieta, pole, a pod nim podpowiedź albo komunikat błędu. */
export function Field({ span, half, describedBy, className, children, ...texts }: FieldProps) {
  const { control, title, note } = useLabel(texts, describedBy);
  return (
    <Cell span={span} half={half} invalid={Boolean(texts.error)} className={cx(styles.field, className)}>
      <CellLabel asChild>
        <div>{title}</div>
      </CellLabel>
      <ControlContext value={control}>{children}</ControlContext>
      {note}
    </Cell>
  );
}

type CheckboxFieldProps = Omit<ComponentProps<"input">, "type"> &
  Pick<CellLayout, "span"> & { label: string; error?: string; note?: string };

/** Komórka z polem wyboru. Dopisek w nawiasie jest częścią nazwy pola. */
export function CheckboxField({ label, error, span, note, ...props }: CheckboxFieldProps) {
  const id = useId();
  return (
    <Cell span={span} invalid={Boolean(error)} className={cx(styles.field, styles.check)}>
      <label>
        <input
          type="checkbox"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? id : undefined}
          {...props}
        />
        <span>
          {label}
          {note && (
            <Text size="small" color="muted">
              {" "}
              ({note})
            </Text>
          )}
        </span>
      </label>
      {error && <Note id={id} text={error} error />}
    </Cell>
  );
}
