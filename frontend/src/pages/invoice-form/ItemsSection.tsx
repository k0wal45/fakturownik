import { useState } from "react";
import { useFieldArray, useFormContext } from "react-hook-form";
import { useT } from "../../i18n";
import { emptyItem } from "../../lib/invoice";
import type { Invoice, Scenario } from "../../types";
import { Button, Flex, Section, Text } from "../../ui";
import ExemptionFields from "./ExemptionFields";
import ItemRow from "./ItemRow";
import type { SectionProps } from "./types";

type Props = SectionProps & { scenario: Scenario };

export default function ItemsSection({ dict, values, preview, scenario }: Props) {
  const t = useT();
  const { control } = useFormContext<Invoice>();
  const items = useFieldArray({ control, name: "items" });
  const [allRates, setAllRates] = useState(false);
  const removable = items.fields.length > 1;

  return (
    <Section
      title={t("form.items")}
      aside={<Text color="muted">{t("form.pricesIn", { currency: values.currency })}</Text>}
    >
      <datalist id="units">
        {dict.units.map((u) => (
          <option key={u} value={u} />
        ))}
      </datalist>
      <div className="items">
        <ItemsHead />
        {items.fields.map((row, i) => {
          const rate = values.items[i]?.vatRate;
          return (
            <ItemRow
              key={row.id}
              index={i}
              vatRates={dict.vatRates.filter((r) => allRates || r.code === rate || scenario.vatRates.includes(r.code))}
              gtu={dict.gtu}
              net={preview?.totals?.lineNet[i]}
              currency={values.currency}
              onRemove={removable ? () => items.remove(i) : undefined}
            />
          );
        })}
      </div>
      <Flex align="center" gap={8} wrap>
        <Button onClick={() => items.append(emptyItem(scenario))}>{t("form.addItem")}</Button>
        <label className="toggle">
          <input type="checkbox" checked={allRates} onChange={(e) => setAllRates(e.target.checked)} />
          {t("form.allRates")}
        </label>
      </Flex>
      {values.items.some((i) => i.vatRate === "zw") && <ExemptionFields bases={dict.exemptionBases} />}
    </Section>
  );
}

/** Nagłówki tylko dla oka: każde pole ma własną etykietę. */
function ItemsHead() {
  const t = useT();
  return (
    <div className="item item-head" aria-hidden="true">
      <span>{t("form.itemName")}</span>
      <span>{t("form.unit")}</span>
      <span>{t("form.quantity")}</span>
      <span>{t("form.unitPrice")}</span>
      <span>{t("form.vatRate")}</span>
      <span>{t("form.net")}</span>
    </div>
  );
}
