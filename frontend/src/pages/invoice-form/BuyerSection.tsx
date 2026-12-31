import { useFormContext } from "react-hook-form";
import BuyerFields from "../../components/BuyerFields";
import { useT } from "../../i18n";
import { buyerId } from "../../lib/invoice";
import type { Buyer, Contractor, Invoice } from "../../types";
import { Field, Section, Select } from "../../ui";
import type { SectionProps } from "./types";

type Props = SectionProps & { contractors: Contractor[] };

export default function BuyerSection({ dict, values, contractors }: Props) {
  const t = useT();
  const { getValues, setValue, formState } = useFormContext<Invoice>();
  const errors = Object.fromEntries(
    Object.entries(formState.errors.buyer ?? {}).map(([k, v]) => [k, (v as { message?: string }).message]),
  );

  function change(patch: Partial<Buyer>) {
    const buyer = { ...getValues("buyer"), ...patch };
    setValue("buyer", buyer, { shouldDirty: true, shouldValidate: formState.isSubmitted });
    // dla innych nabywców to pole jest ukryte, więc nie dałoby się go odznaczyć
    if (buyer.idType !== "EU_VAT") setValue("annotations.triangular", false);
  }

  function fillFrom(contractorId: string) {
    const found = contractors.find((c) => String(c.id) === contractorId);
    if (!found) return;
    const { id, ...buyer } = found;
    const previous = buyerId(getValues("buyer"));
    change(buyer);
    // wybór wersji PDF z kursem był dla poprzedniego kontrahenta, a ten ma swój zapamiętany
    if (previous && previous !== buyerId(getValues("buyer"))) {
      setValue("showPlnConversion", getValues("currency") !== "PLN");
      setValue("plnConversion", {});
    }
  }

  return (
    <Section title={t("form.buyer")}>
      <BuyerFields
        value={values.buyer}
        errors={errors}
        dict={dict}
        onChange={change}
        first={
          contractors.length > 0 && (
            <Field label={t("form.savedContractor")} optional span={6}>
              <Select value="" onChange={(e) => fillFrom(e.target.value)}>
                <option value="">{t("common.choose")}</option>
                {contractors.map((c) => (
                  <option key={c.id} value={c.id}>
                    {[c.name, buyerId(c)].filter(Boolean).join(" – ")}
                  </option>
                ))}
              </Select>
            </Field>
          )
        }
      />
    </Section>
  );
}
