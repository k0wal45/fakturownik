import { useId, type ComponentProps, type ReactNode } from "react";
import { useT } from "../i18n";

export type ControlProps = { id: string; "aria-invalid": boolean; "aria-describedby": string | undefined };

type CellProps = {
  label: string;
  error?: string;
  /** Szerokość w siatce 12 kolumn. */
  span?: number;
};

type Props = CellProps & {
  hint?: string;
  optional?: boolean;
  /** Na telefonie zajmuje pół szerokości zamiast całej. */
  half?: boolean;
  /** Id opisu, który leży poza komórką. */
  describedBy?: string;
  children: (control: ControlProps) => ReactNode;
};

/** Komórka siatki pól: etykieta, pole, a pod nim podpowiedź albo komunikat błędu. */
export default function Field({ label, error, span = 12, hint, optional, half, describedBy, children }: Props) {
  const t = useT();
  const id = useId();
  const note = error || hint;
  const described = [optional && `${id}-optional`, note && `${id}-note`, describedBy].filter(Boolean).join(" ");
  return (
    <div className={`cell field span-${span}${half ? " half" : ""}${error ? " invalid" : ""}`}>
      <div className="cell-label">
        <label htmlFor={id}>{label}</label>
        {optional && <span id={`${id}-optional`}> ({t("common.optional")})</span>}
      </div>
      {children({ id, "aria-invalid": Boolean(error), "aria-describedby": described || undefined })}
      {note && (
        <span id={`${id}-note`} className={error ? "cell-error" : "cell-note"}>
          {note}
        </span>
      )}
    </div>
  );
}

/** Komórka z polem wyboru. Dopisek w nawiasie jest częścią nazwy pola. */
export function Check({
  label,
  error,
  span = 12,
  note,
  ...input
}: CellProps & { note?: string } & ComponentProps<"input">) {
  const id = useId();
  return (
    <div className={`cell field check span-${span}${error ? " invalid" : ""}`}>
      <label>
        <input
          type="checkbox"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? `${id}-note` : undefined}
          {...input}
        />
        <span>
          {label}
          {note && <span className="cell-note"> ({note})</span>}
        </span>
      </label>
      {error && (
        <span id={`${id}-note`} className="cell-error">
          {error}
        </span>
      )}
    </div>
  );
}
