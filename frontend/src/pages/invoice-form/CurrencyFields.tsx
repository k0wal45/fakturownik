import { useId } from "react";
import { useFormContext } from "react-hook-form";
import { useT } from "../../i18n";
import { formatDate } from "../../lib/dates";
import type { Invoice, Preview } from "../../types";
import { Cell, CheckboxField, Field, Input, Select, Text } from "../../ui";
import type { SectionProps } from "./types";

/** Waluta, a dla obcej także kurs i przeliczenie na PDF. */
export default function CurrencyFields({ dict, values, preview }: SectionProps) {
  const t = useT();
  const { register, setValue, formState } = useFormContext<Invoice>();
  const { errors } = formState;
  const rateId = useId();
  const foreign = values.currency !== "PLN";
  // brak kursu z NBP widać od razu, a nie dopiero po „Generuj XML”
  const rateError =
    errors.exchangeRate?.rate?.message ??
    (values.exchangeRate.mode === "NBP" ? preview?.fields["exchangeRate.rate"] : undefined);
  const ownRate = values.exchangeRate.mode === "MANUAL" || Boolean(rateError);

  return (
    <>
      <Field label={t("form.currency")} error={errors.currency?.message} span={foreign ? 2 : 12} half={foreign}>
        <Select
          {...register("currency", {
            onChange: (e: { target: { value: string } }) => setValue("showPlnConversion", e.target.value !== "PLN"),
          })}
        >
          {dict.currencies.map((c) => (
            <option key={c}>{c}</option>
          ))}
        </Select>
      </Field>
      {foreign && (
        <>
          <Field label={t("form.rate")} describedBy={ownRate ? undefined : rateId} span={4} half>
            <Select {...register("exchangeRate.mode")}>
              <option value="NBP">{t("form.rateNBP")}</option>
              <option value="MANUAL">{t("form.rateManual")}</option>
            </Select>
          </Field>
          {ownRate ? (
            <Field label={t("form.rateValue", { currency: values.currency })} error={rateError} span={6}>
              <Input
                inputMode="decimal"
                {...register("exchangeRate.rate", { onChange: () => setValue("exchangeRate.mode", "MANUAL") })}
              />
            </Field>
          ) : (
            <RateInfo id={rateId} preview={preview} />
          )}
          <CheckboxField label={t("form.showPln")} {...register("showPlnConversion")} />
        </>
      )}
    </>
  );
}

/** Kurs, z którego liczone są kwoty w złotych, i data, od której zależy. */
function RateInfo({ id, preview }: { id: string; preview: Preview | undefined }) {
  const t = useT();
  const r = preview?.rate;
  const from = preview?.rateReference;
  const notes = r?.table && [
    from && t(`form.rateFrom.${from.kind}`, { date: formatDate(from.date) }),
    r.provisional && t("form.rateProvisional"),
  ];
  return (
    <Cell span={6} readOnly id={id}>
      {r && (
        <>
          <span className="cell-value">
            {r.table
              ? t("form.rateInfo", { rate: r.rate, table: r.table, date: formatDate(r.date ?? "") })
              : t("form.rateInfoManual", { rate: r.rate })}
          </span>{" "}
          <Text size="small" color="muted">
            {notes && notes.filter(Boolean).join(" ")}
          </Text>
        </>
      )}
    </Cell>
  );
}
