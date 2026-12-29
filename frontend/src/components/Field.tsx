import { useId, type ReactNode } from "react";

export type ControlProps = { id: string; "aria-invalid": boolean; "aria-describedby": string | undefined };

type Props = {
  label: string;
  error?: string;
  hint?: string;
  wide?: boolean;
  children: (control: ControlProps) => ReactNode;
};

/** Etykieta, pole i komunikat błędu powiązane dla czytników ekranu. */
export default function Field({ label, error, hint, wide, children }: Props) {
  const id = useId();
  const note = error || hint;
  return (
    <div className={wide ? "field wide" : "field"}>
      <label htmlFor={id}>{label}</label>
      {children({ id, "aria-invalid": Boolean(error), "aria-describedby": note ? `${id}-note` : undefined })}
      {note && (
        <span id={`${id}-note`} className={error ? "field-error" : "field-hint"}>
          {note}
        </span>
      )}
    </div>
  );
}
