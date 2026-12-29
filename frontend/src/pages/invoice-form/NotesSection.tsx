import { Fragment } from "react";
import { useFieldArray, useFormContext } from "react-hook-form";
import { useT } from "../../i18n";
import type { Invoice } from "../../types";
import { Button, CellAction, Field, Fields, Input, Section } from "../../ui";

/** Dodatkowy opis: pary nazwa i treść, np. numer umowy. */
export default function NotesSection() {
  const t = useT();
  const { control, register, formState } = useFormContext<Invoice>();
  const notes = useFieldArray({ control, name: "notes" });
  const errors = formState.errors.notes;
  return (
    <Section
      title={t("form.notes")}
      aside={
        <Button variant="ghost" size="small" onClick={() => notes.append({ key: "", value: "" })}>
          {t("form.addNote")}
        </Button>
      }
    >
      {notes.fields.length > 0 && (
        <Fields>
          {notes.fields.map((n, i) => (
            <Fragment key={n.id}>
              <Field label={t("form.noteKey")} error={errors?.[i]?.key?.message} span={4}>
                <Input placeholder={t("form.noteKeyHint")} {...register(`notes.${i}.key`)} />
              </Field>
              <Field label={t("form.noteValue")} error={errors?.[i]?.value?.message} span={6}>
                <Input placeholder={t("form.noteValueHint")} {...register(`notes.${i}.value`)} />
              </Field>
              <CellAction span={2}>
                <Button color="danger" onClick={() => notes.remove(i)}>
                  {t("common.delete")}
                </Button>
              </CellAction>
            </Fragment>
          ))}
        </Fields>
      )}
    </Section>
  );
}
