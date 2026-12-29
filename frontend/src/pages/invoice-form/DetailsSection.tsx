import { useFormContext } from "react-hook-form";
import { useLang, useT } from "../../i18n";
import type { Invoice } from "../../types";
import { Field, Fields, Input, Section, Select } from "../../ui";
import CurrencyFields from "./CurrencyFields";
import type { SectionProps } from "./types";
import { useIssueDateChange } from "./useIssueDateChange";

type Props = SectionProps & { suggestedNumber: string; onError: (e: unknown) => void };

/** Numer, rodzaj, daty i waluta. */
export default function DetailsSection({ suggestedNumber, onError, ...section }: Props) {
  const { dict, values, preview } = section;
  const t = useT();
  const lang = useLang();
  const { register, formState } = useFormContext<Invoice>();
  const { errors } = formState;
  const issueDateChanged = useIssueDateChange(suggestedNumber, onError);
  const numberError = errors.number?.message ?? (values.number ? preview?.fields.number : undefined);

  return (
    <Section title={t("form.details")}>
      <Fields>
        <Field label={t("form.number")} error={numberError} span={4}>
          <Input {...register("number")} />
        </Field>
        <Field label={t("form.type")} error={errors.invoiceType?.message} span={4}>
          <Select {...register("invoiceType")}>
            {dict.invoiceTypes.map((o) => (
              <option key={o.code} value={o.code} disabled={!o.enabled}>
                {o.label[lang]}
                {!o.enabled && ` (${t("form.soon")})`}
              </option>
            ))}
          </Select>
        </Field>
        <Field label={t("form.issuePlace")} error={errors.issuePlace?.message} optional span={4}>
          <Input {...register("issuePlace")} />
        </Field>
        <Field label={t("form.issueDate")} error={errors.issueDate?.message} span={3} half>
          <Input
            type="date"
            {...register("issueDate", {
              onChange: (e: { target: { value: string } }) => void issueDateChanged(e.target.value),
            })}
          />
        </Field>
        <Field label={t("form.saleMode")} span={3} half>
          <Select {...register("saleDateMode")}>
            <option value="SINGLE_DATE">{t("form.SINGLE_DATE")}</option>
            <option value="PERIOD">{t("form.PERIOD")}</option>
          </Select>
        </Field>
        {values.saleDateMode === "SINGLE_DATE" ? (
          <Field label={t("form.saleDate")} error={errors.saleDate?.message} optional span={6}>
            <Input type="date" {...register("saleDate")} />
          </Field>
        ) : (
          <>
            <Field label={t("form.periodFrom")} error={errors.periodFrom?.message} span={3} half>
              <Input type="date" {...register("periodFrom")} />
            </Field>
            <Field label={t("form.periodTo")} error={errors.periodTo?.message} span={3} half>
              <Input type="date" {...register("periodTo")} />
            </Field>
          </>
        )}
        <CurrencyFields {...section} />
      </Fields>
    </Section>
  );
}
