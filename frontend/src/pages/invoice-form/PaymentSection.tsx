import { useFormContext } from "react-hook-form";
import CodeOptions from "../../components/CodeOptions";
import { useT } from "../../i18n";
import { addDays } from "../../lib/dates";
import type { Invoice } from "../../types";
import { CheckboxField, Field, Fields, Input, Section, Select, ToggleGroup } from "../../ui";
import type { SectionProps } from "./types";
import styles from "./PaymentSection.module.css";

export default function PaymentSection({ dict, values }: SectionProps) {
  const t = useT();
  const { register, formState } = useFormContext<Invoice>();
  const errors = formState.errors.payment;
  return (
    <Section title={t("form.payment")}>
      <Fields>
        <Field label={t("form.dueDate")} error={errors?.dueDate?.message} optional span={6}>
          <Input type="date" {...register("payment.dueDate")} />
          <DueDateShortcuts values={values} />
        </Field>
        <Field label={t("form.method")} error={errors?.method?.message} optional span={6}>
          <Select {...register("payment.method")}>
            <option value="">{t("form.none")}</option>
            <CodeOptions items={dict.paymentMethods} />
          </Select>
        </Field>
        <Field label={t("party.iban")} error={errors?.iban?.message}>
          <Input {...register("payment.iban")} />
        </Field>
        <Field label={t("party.swift")} error={errors?.swift?.message} optional span={4}>
          <Input {...register("payment.swift")} />
        </Field>
        <Field label={t("party.bankName")} error={errors?.bankName?.message} optional span={8}>
          <Input {...register("payment.bankName")} />
        </Field>
        <CheckboxField label={t("form.paid")} {...register("payment.paid")} />
        {values.payment.paid && (
          <Field label={t("form.paidDate")} error={errors?.paidDate?.message}>
            <Input type="date" {...register("payment.paidDate")} />
          </Field>
        )}
      </Fields>
    </Section>
  );
}

const SHORTCUTS = [7, 14, 30];

/** Termin płatności za 7, 14 albo 30 dni od daty wystawienia. */
function DueDateShortcuts({ values }: { values: Invoice }) {
  const t = useT();
  const { setValue } = useFormContext<Invoice>();
  const { issueDate, payment } = values;
  const chosen = issueDate && SHORTCUTS.find((n) => addDays(issueDate, n) === payment.dueDate);
  return (
    <ToggleGroup.Root
      className={styles.terms}
      aria-label={t("form.daysFromIssue")}
      value={String(chosen)}
      onValueChange={(days) => setValue("payment.dueDate", addDays(issueDate, Number(days)))}
    >
      {SHORTCUTS.map((n) => (
        <ToggleGroup.Item
          key={n}
          className={styles.term}
          value={String(n)}
          color="accent"
          size="small"
          disabled={!issueDate}
        >
          {t("form.days", { n })}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  );
}
