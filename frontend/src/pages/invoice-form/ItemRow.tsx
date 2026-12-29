import { useFormContext } from "react-hook-form";
import CodeOptions from "../../components/CodeOptions";
import { useLang, useT } from "../../i18n";
import { formatNumber } from "../../lib/money";
import type { Dictionaries, Invoice } from "../../types";
import { Button, Cell, Field, Fields, Input, Select, VisuallyHidden } from "../../ui";

type Props = {
  index: number;
  vatRates: Dictionaries["vatRates"];
  gtu: string[];
  /** Wartość netto policzona przez serwer. */
  net?: string;
  currency: string;
  /** Bez tej funkcji pozycji nie da się usunąć: faktura musi mieć co najmniej jedną. */
  onRemove?: () => void;
};

/** Pozycja faktury: na komputerze wygląda jak wiersz tabeli, ale jest osobną grupą pól. */
export default function ItemRow({ index: i, vatRates, gtu, net, currency, onRemove }: Props) {
  const t = useT();
  const lang = useLang();
  const { register, formState } = useFormContext<Invoice>();
  const errors = formState.errors.items?.[i];
  return (
    <fieldset className="item">
      <VisuallyHidden asChild>
        <legend>{t("form.itemNo", { n: i + 1 })}</legend>
      </VisuallyHidden>
      <Field label={t("form.itemName")} error={errors?.name?.message}>
        <Input {...register(`items.${i}.name`)} />
      </Field>
      <Field label={t("form.unit")} error={errors?.unit?.message} half>
        <Input list="units" {...register(`items.${i}.unit`)} />
      </Field>
      <Field label={t("form.quantity")} error={errors?.quantity?.message} half>
        <Input inputMode="decimal" {...register(`items.${i}.quantity`)} />
      </Field>
      <Field label={t("form.unitPrice")} error={errors?.unitPrice?.message} half>
        <Input inputMode="decimal" {...register(`items.${i}.unitPrice`)} />
      </Field>
      <Field label={t("form.vatRate")} error={errors?.vatRate?.message} half>
        <Select {...register(`items.${i}.vatRate`)}>
          <CodeOptions items={vatRates} />
        </Select>
      </Field>
      <Cell readOnly className="item-net">
        <span className="cell-label">{t("form.net")}</span>
        <strong>
          {net ? formatNumber(net, lang) : "—"}
          {net && <span className="item-currency"> {currency}</span>}
        </strong>
      </Cell>
      <Cell className="item-foot">
        <details open={errors?.gtu || errors?.pkwiu || errors?.cn ? true : undefined}>
          <summary>{t("form.codes")}</summary>
          <Fields>
            <Field label="GTU" error={errors?.gtu?.message} optional span={4}>
              <Select {...register(`items.${i}.gtu`)}>
                <option value="">{t("form.none")}</option>
                {gtu.map((g) => (
                  <option key={g}>{g}</option>
                ))}
              </Select>
            </Field>
            <Field label="PKWiU" error={errors?.pkwiu?.message} optional span={4}>
              <Input {...register(`items.${i}.pkwiu`)} />
            </Field>
            <Field label="CN" error={errors?.cn?.message} optional span={4}>
              <Input {...register(`items.${i}.cn`)} />
            </Field>
          </Fields>
        </details>
        {onRemove && (
          <Button variant="quiet" size="small" aria-label={t("form.removeItem", { n: i + 1 })} onClick={onRemove}>
            {t("form.removeItemShort")}
          </Button>
        )}
      </Cell>
    </fieldset>
  );
}
