import { useState, type ReactNode } from "react";
import { api, ApiError } from "../api";
import { useT } from "../i18n";
import { BUYER_ID_TYPES, type Buyer, type BuyerIdType, type Dictionaries, type ViesResult } from "../types";
import { countryOf, withIdType } from "../lib/invoice";
import CountrySelect from "./CountrySelect";
import Field, { Check } from "./Field";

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
    <div className="fields">
      {first}
      <Field label={t("buyer.idType")} error={errors.idType} span={first ? 6 : 12}>
        {(p) => (
          <select
            {...p}
            value={value.idType}
            onChange={(e) => onChange(withIdType(value, e.target.value as BuyerIdType))}
          >
            {BUYER_ID_TYPES.map((k) => (
              <option key={k} value={k}>
                {t(`buyer.${k}`)}
              </option>
            ))}
          </select>
        )}
      </Field>

      {value.idType === "PL_NIP" && (
        <Field label={t("buyer.nip")} error={errors.nip} span={4}>
          {(p) => <input {...p} inputMode="numeric" {...text("nip")} />}
        </Field>
      )}
      {value.idType === "EU_VAT" && (
        <>
          <Field label={t("buyer.kodUE")} error={errors.kodUE} span={3} half>
            {(p) => (
              <CountrySelect
                {...p}
                countries={dict.euVatPrefixes.filter((c) => c.code !== "PL")}
                showCode
                value={value.kodUE}
                onChange={(e) => {
                  const kodUE = e.target.value;
                  onChange({ kodUE, countryCode: countryOf({ ...value, kodUE }) }); // adres zwykle jest w tym samym kraju
                }}
              />
            )}
          </Field>
          <Field label={t("buyer.nrVatUE")} error={errors.nrVatUE} span={5} half>
            {(p) => <input {...p} {...text("nrVatUE")} />}
          </Field>
          <Vies key={value.kodUE + value.nrVatUE} buyer={value} onUse={onChange} />
        </>
      )}
      {value.idType === "OTHER_ID" && (
        <>
          <Field label={t("buyer.idCountry")} error={errors.idCountry} optional span={6}>
            {(p) => (
              <CountrySelect
                {...p}
                countries={dict.countries}
                value={value.idCountry}
                onChange={(e) => {
                  const idCountry = e.target.value;
                  const chosen = value.countryCode !== "" && value.countryCode !== value.idCountry;
                  onChange({ idCountry, countryCode: chosen || !idCountry ? value.countryCode : idCountry });
                }}
              />
            )}
          </Field>
          <Field label={t("buyer.nrId")} error={errors.nrId} span={6}>
            {(p) => <input {...p} {...text("nrId")} />}
          </Field>
        </>
      )}

      <Field label={t("buyer.name")} error={errors.name} span={value.idType === "PL_NIP" ? 8 : 12}>
        {(p) => <input {...p} {...text("name")} />}
      </Field>
      <Field label={t("party.address1")} error={errors.addressL1} hint={t("party.address1Hint")} span={5}>
        {(p) => <input {...p} {...text("addressL1")} />}
      </Field>
      <Field label={t("party.address2")} error={errors.addressL2} hint={t("party.address2Hint")} optional span={4}>
        {(p) => <input {...p} {...text("addressL2")} />}
      </Field>
      <Field label={t("party.country")} error={errors.countryCode} span={3}>
        {(p) => (
          <CountrySelect
            {...p}
            countries={dict.countries}
            value={value.countryCode}
            onChange={(e) => onChange({ countryCode: e.target.value })}
          />
        )}
      </Field>
      <Field label={t("party.email")} error={errors.email} optional span={6}>
        {(p) => <input {...p} type="email" {...text("email")} />}
      </Field>
      <Field label={t("party.phone")} error={errors.phone} optional span={6}>
        {(p) => <input {...p} type="tel" {...text("phone")} />}
      </Field>
      {value.idType === "PL_NIP" && (
        <>
          <Check
            label={t("buyer.jst")}
            span={6}
            checked={value.jst}
            onChange={(e) => onChange({ jst: e.target.checked })}
          />
          <Check
            label={t("buyer.gv")}
            span={6}
            checked={value.gv}
            onChange={(e) => onChange({ gv: e.target.checked })}
          />
        </>
      )}
    </div>
  );
}

/** Przycisk sprawdzenia i wynik jako kolejne komórki siatki. */
function Vies({ buyer, onUse }: { buyer: Buyer; onUse: (patch: Partial<Buyer>) => void }) {
  const t = useT();
  const [state, setState] = useState<"idle" | "busy" | ViesResult | { error: string }>("idle");

  async function check() {
    setState("busy");
    try {
      setState(await api.vies(buyer.kodUE, buyer.nrVatUE));
    } catch (e) {
      setState({ error: e instanceof ApiError ? (Object.values(e.fields)[0] ?? e.message) : t("error.unknown") });
    }
  }

  const result = typeof state === "object" && "valid" in state ? state : null;
  const error = typeof state === "object" && "error" in state ? state.error : "";
  return (
    <>
      <div className="cell action span-4">
        <button type="button" onClick={check} disabled={state === "busy" || !buyer.kodUE || !buyer.nrVatUE}>
          {state === "busy" ? t("buyer.viesBusy") : t("buyer.vies")}
        </button>
      </div>
      <div className="vies-result" role="status">
        {result && (
          <div className={result.valid ? "cell ok span-12" : "cell alert span-12"}>
            <p>
              <strong>{t(result.valid ? "buyer.viesValid" : "buyer.viesInvalid")}</strong>
              {result.name && ` ${result.name}, ${result.address.replaceAll("\n", ", ")}`}
            </p>
            {result.name && (
              <button
                type="button"
                className="small"
                onClick={() => {
                  const [addressL1, ...rest] = result.address.split("\n");
                  onUse({ name: result.name, addressL1, addressL2: rest.join(", ") });
                }}
              >
                {t("buyer.viesUse")}
              </button>
            )}
          </div>
        )}
        {error && <p className="cell alert span-12">{error}</p>}
      </div>
    </>
  );
}
