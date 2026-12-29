import { useId, useState, type ComponentProps } from "react";
import { useT } from "../i18n";

type Props = { label: string; error?: string; hint?: string; optional?: boolean } & ComponentProps<"input">;

/** Komórka z wyborem pliku. Natywne pole leży na przycisku, a nazwę wybranego pliku pokazujemy obok. */
export default function FileField({ label, error, hint, optional, onChange, ...input }: Props) {
  const t = useT();
  const id = useId();
  const [fileName, setFileName] = useState("");
  const note = error || hint;
  const described = [optional && `${id}-optional`, note && `${id}-note`].filter(Boolean).join(" ");
  return (
    <div className={`cell file span-12${error ? " invalid" : ""}`}>
      <div>
        <label htmlFor={id}>{label}</label>
        {optional && <span id={`${id}-optional`}> ({t("common.optional")})</span>}
        {fileName && <strong>{fileName}</strong>}
        {note && (
          <span id={`${id}-note`} className={error ? "cell-error" : "cell-note"}>
            {note}
          </span>
        )}
      </div>
      <span className="button file-button">
        <span aria-hidden="true">{t("common.chooseFile")}</span>
        <input
          {...input}
          id={id}
          type="file"
          aria-invalid={Boolean(error)}
          aria-describedby={described || undefined}
          onChange={(e) => {
            setFileName(e.target.files?.[0]?.name ?? "");
            onChange?.(e);
          }}
        />
      </span>
    </div>
  );
}
