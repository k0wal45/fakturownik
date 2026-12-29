import { useFormContext } from "react-hook-form";
import { useT } from "../../i18n";
import type { Invoice } from "../../types";
import { CheckboxField, Fields, Heading, Text } from "../../ui";
import styles from "./AnnotationsSection.module.css";

const ANNOTATIONS = ["reverseCharge", "splitPayment", "cashMethod", "selfBilling", "triangular"] as const;

/** Zwinięta sekcja adnotacji. Zaznaczone widać w nagłówku, bez rozwijania. */
export default function AnnotationsSection({ values }: { values: Invoice }) {
  const t = useT();
  const { register, formState } = useFormContext<Invoice>();
  const errors = formState.errors.annotations;
  // przy tych stawkach odwrotne obciążenie jest obowiązkowe
  const reverseForced = values.items.some((i) => i.vatRate === "np II" || i.vatRate === "oo");
  const marked = ANNOTATIONS.filter((k) => values.annotations[k] || (k === "reverseCharge" && reverseForced));
  const reverseCharge = { label: t("form.reverseCharge"), error: errors?.reverseCharge?.message, span: 6 } as const;

  return (
    <details className={styles.annotations} open={errors ? true : undefined}>
      <summary>
        <Heading as="h2" className={styles.title}>
          {t("form.annotations")}
        </Heading>{" "}
        <Text size="medium" color="muted">
          {marked.map((k) => t(`form.${k}`)).join(", ")}
        </Text>
      </summary>
      <Fields className={styles.fields}>
        {reverseForced ? (
          <CheckboxField key="forced" {...reverseCharge} note={t("form.reverseForced")} checked disabled />
        ) : (
          <CheckboxField key="free" {...reverseCharge} {...register("annotations.reverseCharge")} />
        )}
        <CheckboxField label={t("form.splitPayment")} span={6} {...register("annotations.splitPayment")} />
        <CheckboxField label={t("form.cashMethod")} span={6} {...register("annotations.cashMethod")} />
        <CheckboxField label={t("form.selfBilling")} span={6} {...register("annotations.selfBilling")} />
        {values.buyer.idType === "EU_VAT" && (
          <CheckboxField label={t("form.triangular")} {...register("annotations.triangular")} />
        )}
      </Fields>
    </details>
  );
}
