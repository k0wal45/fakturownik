import {
  createContext,
  useContext,
  useId,
  useState,
  type ComponentProps,
  type HTMLAttributes,
  type ReactNode,
} from "react";
import { useT } from "../i18n";
import { Button } from "./Button";
import { cx } from "./cx";
import { Slot } from "./Slot";
import { Text } from "./Text";

/** Siatka 12 kolumn, w której komórki stykają się krawędziami jak w druku faktury. */
export function Fields({ className, ...props }: ComponentProps<"div">) {
  return <div {...props} className={cx("fields", className)} />;
}

type CellLayout = {
  /** Szerokość w siatce 12 kolumn. */
  span?: 2 | 3 | 4 | 5 | 6 | 8 | 12;
  /** Na telefonie zajmuje pół szerokości zamiast całej. */
  half?: boolean;
};
type CellProps = HTMLAttributes<HTMLElement> &
  CellLayout & { readOnly?: boolean; invalid?: boolean; asChild?: boolean };

export function Cell({ span = 12, half, readOnly, invalid, asChild, className, ...props }: CellProps) {
  const Comp = asChild ? Slot : "div";
  const state = [half && "half", readOnly && "readonly", invalid && "invalid"];
  return <Comp {...props} className={cx("cell", `span-${span}`, ...state, className)} />;
}

/** Przycisk na całą komórkę. */
export function CellAction(props: { span?: CellLayout["span"]; children: ReactNode }) {
  return <Cell {...props} className="action" />;
}

type ControlProps = { id: string; "aria-invalid": boolean; "aria-describedby": string | undefined };
/** Field podaje tędy swojemu polu id, stan błędu i opis, więc nie trzeba ich przepisywać przy każdym polu. */
const ControlContext = createContext<ControlProps | undefined>(undefined);

export function Input(props: ComponentProps<"input">) {
  return <input {...useContext(ControlContext)} {...props} />;
}

export function Select(props: ComponentProps<"select">) {
  return <select {...useContext(ControlContext)} {...props} />;
}

type LabelProps = { label: string; error?: string; hint?: string; optional?: boolean };

/** Etykieta, dopisek „(opcjonalnie)” i podpowiedź albo błąd, połączone z polem przez id. */
function useLabel({ label, error, hint, optional }: LabelProps, describedBy?: string) {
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

function Note({ id, text, error }: { id: string; text: string; error: boolean }) {
  return (
    <Text id={id} size={error ? "medium" : "small"} color={error ? "danger" : "muted"}>
      {text}
    </Text>
  );
}

type FieldProps = LabelProps &
  CellLayout & {
    /** Id opisu, który leży poza komórką. */
    describedBy?: string;
    /** Jedno pole (Input albo Select) i ewentualne dodatki. */
    children: ReactNode;
  };

/** Komórka z polem: etykieta, pole, a pod nim podpowiedź albo komunikat błędu. */
export function Field({ span, half, describedBy, children, ...texts }: FieldProps) {
  const { control, title, note } = useLabel(texts, describedBy);
  return (
    <Cell span={span} half={half} invalid={Boolean(texts.error)} className="field">
      <div className="cell-label">{title}</div>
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
    <Cell span={span} invalid={Boolean(error)} className="field check">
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

type FileFieldProps = Omit<ComponentProps<"input">, "type"> & LabelProps;

/** Komórka z wyborem pliku. Natywne pole leży na przycisku, a nazwę wybranego pliku pokazujemy obok. */
export function FileField({ label, error, hint, optional, onChange, ...props }: FileFieldProps) {
  const t = useT();
  const [fileName, setFileName] = useState("");
  const { control, title, note } = useLabel({ label, error, hint, optional });
  return (
    <Cell invalid={Boolean(error)} className="file">
      <div>
        {title}
        {fileName && <strong>{fileName}</strong>}
        {note}
      </div>
      <Button asChild className="file-button">
        <span>
          <span aria-hidden="true">{t("common.chooseFile")}</span>
          <input
            {...props}
            {...control}
            type="file"
            onChange={(e) => {
              setFileName(e.target.files?.[0]?.name ?? "");
              onChange?.(e);
            }}
          />
        </span>
      </Button>
    </Cell>
  );
}
