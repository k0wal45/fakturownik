import { useFormContext } from "react-hook-form";
import { useT } from "../../i18n";
import { EXEMPTION_KINDS, type Invoice } from "../../types";
import { Field, Fields, Input, Select } from "../../ui";

/** Podstawa zwolnienia z VAT, wymagana przy stawce „zw.”. */
export default function ExemptionFields({ bases }: { bases: string[] }) {
  const t = useT();
  const { register, formState } = useFormContext<Invoice>();
  const errors = formState.errors.annotations?.exemption;
  return (
    <fieldset>
      <legend>{t("form.exemption")}</legend>
      <datalist id="exemptions">
        {bases.map((b) => (
          <option key={b} value={b} />
        ))}
      </datalist>
      <Fields>
        <Field label={t("form.exemptionKind")} error={errors?.kind?.message} span={4}>
          <Select {...register("annotations.exemption.kind")}>
            <option value="">{t("common.choose")}</option>
            {EXEMPTION_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`form.${k}`)}
              </option>
            ))}
          </Select>
        </Field>
        <Field label={t("form.exemptionText")} error={errors?.text?.message} span={8}>
          <Input list="exemptions" {...register("annotations.exemption.text")} />
        </Field>
      </Fields>
    </fieldset>
  );
}
