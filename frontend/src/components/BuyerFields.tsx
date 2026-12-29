import type { ReactNode } from "react";
import { useT } from "../i18n";
import { countryOf, withIdType } from "../lib/invoice";
import { BUYER_ID_TYPES, type Buyer, type BuyerIdType, type Dictionaries } from "../types";
import { CheckboxField, Field, Fields, Input, Select } from "../ui";
import CountrySelect from "./CountrySelect";
import ViesCheck from "./ViesCheck";

type Props = {
  value: Buyer;
  errors: Partial<Record<keyof Buyer, string>>;
  dict: Dictionaries;
  onChange: (patch: Partial<Buyer>) => void;
  /** Komórka na początku siatki, szeroka na pół wiersza. */
  first?: ReactNode;
};

export default function BuyerFields({ value, errors, dict, onChange, first }: Props) {
  const t = useT();
  const text = (field: "nip" | "nrVatUE" | "nrId" | "name" | "addressL1" | "addressL2" | "email" | "phone") => ({
    value: value[field],
    onChange: (e: { target: { value: string } }) => onChange({ [field]: e.target.value }),
  });

  return (
    <Fields>
      {first}
      <Field label={t("buyer.idType")} error={errors.idType} span={first ? 6 : 12}>
        <Select value={value.idType} onChange={(e) => onChange(withIdType(value, e.target.value as BuyerIdType))}>
          {BUYER_ID_TYPES.map((k) => (
            <option key={k} value={k}>
              {t(`buyer.${k}`)}
            </option>
          ))}
        </Select>
      </Field>

      {value.idType === "PL_NIP" && (
        <Field label={t("buyer.nip")} error={errors.nip} span={4}>
          <Input inputMode="numeric" {...text("nip")} />
        </Field>
      )}
      {value.idType === "EU_VAT" && (
        <>
          <Field label={t("buyer.kodUE")} error={errors.kodUE} span={3} half>
            <CountrySelect
              countries={dict.euVatPrefixes.filter((c) => c.code !== "PL")}
              showCode
              value={value.kodUE}
              onChange={(e) => {
                const kodUE = e.target.value;
                onChange({ kodUE, countryCode: countryOf({ ...value, kodUE }) }); // adres zwykle jest w tym samym kraju
              }}
            />
          </Field>
          <Field label={t("buyer.nrVatUE")} error={errors.nrVatUE} span={5} half>
            <Input {...text("nrVatUE")} />
          </Field>
          <ViesCheck key={value.kodUE + value.nrVatUE} buyer={value} onUse={onChange} />
        </>
      )}
      {value.idType === "OTHER_ID" && (
        <>
          <Field label={t("buyer.idCountry")} error={errors.idCountry} optional span={6}>
            <CountrySelect
              countries={dict.countries}
              value={value.idCountry}
              onChange={(e) => {
                const idCountry = e.target.value;
                const chosen = value.countryCode !== "" && value.countryCode !== value.idCountry;
                onChange({ idCountry, countryCode: chosen || !idCountry ? value.countryCode : idCountry });
              }}
            />
          </Field>
          <Field label={t("buyer.nrId")} error={errors.nrId} span={6}>
            <Input {...text("nrId")} />
          </Field>
        </>
      )}

      <Field label={t("buyer.name")} error={errors.name} span={value.idType === "PL_NIP" ? 8 : 12}>
        <Input {...text("name")} />
      </Field>
      <Field label={t("party.address1")} error={errors.addressL1} hint={t("party.address1Hint")} span={5}>
        <Input {...text("addressL1")} />
      </Field>
      <Field label={t("party.address2")} error={errors.addressL2} hint={t("party.address2Hint")} optional span={4}>
        <Input {...text("addressL2")} />
      </Field>
      <Field label={t("party.country")} error={errors.countryCode} span={3}>
        <CountrySelect
          countries={dict.countries}
          value={value.countryCode}
          onChange={(e) => onChange({ countryCode: e.target.value })}
        />
      </Field>
      <Field label={t("party.email")} error={errors.email} optional span={6}>
        <Input type="email" {...text("email")} />
      </Field>
      <Field label={t("party.phone")} error={errors.phone} optional span={6}>
        <Input type="tel" {...text("phone")} />
      </Field>
      {value.idType === "PL_NIP" && (
        <>
          <CheckboxField
            label={t("buyer.jst")}
            span={6}
            checked={value.jst}
            onChange={(e) => onChange({ jst: e.target.checked })}
          />
          <CheckboxField
            label={t("buyer.gv")}
            span={6}
            checked={value.gv}
            onChange={(e) => onChange({ gv: e.target.checked })}
          />
        </>
      )}
    </Fields>
  );
}
