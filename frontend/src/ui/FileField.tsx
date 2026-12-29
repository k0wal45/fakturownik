import { useState, type ComponentProps } from "react";
import { useT } from "../i18n";
import { Button } from "./Button";
import { Cell } from "./Cell";
import { useLabel, type LabelProps } from "./Field";
import styles from "./FileField.module.css";

type Props = Omit<ComponentProps<"input">, "type"> & LabelProps;

/** Komórka z wyborem pliku. Natywne pole leży na przycisku, a nazwę wybranego pliku pokazujemy obok. */
export function FileField({ label, error, hint, optional, onChange, ...props }: Props) {
  const t = useT();
  const [fileName, setFileName] = useState("");
  const { control, title, note } = useLabel({ label, error, hint, optional });
  return (
    <Cell invalid={Boolean(error)} className={styles.file}>
      <div className={styles.about}>
        {title}
        {fileName && <strong>{fileName}</strong>}
        {note}
      </div>
      <Button asChild className={styles.button}>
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
