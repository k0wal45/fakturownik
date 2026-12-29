import { useState } from "react";
import { api, ApiError } from "../api";
import { useT } from "../i18n";
import { BUYER_ID_TYPES, type Buyer, type BuyerIdType, type Dictionaries, type ViesResult } from "../types";
import { countryOf, withIdType } from "../lib/invoice";
import CountrySelect from "./CountrySelect";
import Field from "./Field";

type Props = {
  value: Buyer;
  errors: Partial<Record<keyof Buyer, string>>;
  dict: Dictionaries;
  onChange: (patch: Partial<Buyer>) => void;
};

export default function BuyerFields({ value, errors, dict, onChange }: Props) {
  const t = useT();
  const text = (field: "nip" | "nrVatUE" | "nrId" | "name" | "addressL1" | "addressL2" | "email" | "phone") => ({
    value: value[field],
    onChange: (e: { target: { value: string } }) => onChange({ [field]: e.target.value }),
  });

  return (
    <div className="grid">
      <Field label={t("buyer.idType")} error={errors.idType} wide>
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
        <Field label={t("buyer.nip")} error={errors.nip} wide>
          {(p) => <input {...p} inputMode="numeric" {...text("nip")} />}
        </Field>
      )}
      {value.idType === "EU_VAT" && (
        <>
          <Field label={t("buyer.kodUE")} error={errors.kodUE}>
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
          <Field label={t("buyer.nrVatUE")} error={errors.nrVatUE}>
            {(p) => <input {...p} {...text("nrVatUE")} />}
          </Field>
          <Vies key={value.kodUE + value.nrVatUE} buyer={value} onUse={onChange} />
        </>
      )}
      {value.idType === "OTHER_ID" && (
        <>
          <Field label={t("buyer.idCountry")} error={errors.idCountry} hint={t("common.optional")}>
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
          <Field label={t("buyer.nrId")} error={errors.nrId}>
            {(p) => <input {...p} {...text("nrId")} />}
          </Field>
        </>
      )}

      <Field label={t("buyer.name")} error={errors.name} wide>
        {(p) => <input {...p} {...text("name")} />}
      </Field>
      <Field label={t("party.address1")} error={errors.addressL1} hint={t("party.address1Hint")}>
        {(p) => <input {...p} {...text("addressL1")} />}
      </Field>
      <Field label={t("party.address2")} error={errors.addressL2} hint={t("party.address2Hint")}>
        {(p) => <input {...p} {...text("addressL2")} />}
      </Field>
      <Field label={t("party.country")} error={errors.countryCode} wide>
        {(p) => (
          <CountrySelect
            {...p}
            countries={dict.countries}
            value={value.countryCode}
            onChange={(e) => onChange({ countryCode: e.target.value })}
          />
        )}
      </Field>
      <Field label={t("party.email")} error={errors.email} hint={t("common.optional")}>
        {(p) => <input {...p} type="email" {...text("email")} />}
      </Field>
      <Field label={t("party.phone")} error={errors.phone} hint={t("common.optional")}>
        {(p) => <input {...p} type="tel" {...text("phone")} />}
      </Field>
      {value.idType === "PL_NIP" && (
        <div className="checks wide">
          <label>
            <input type="checkbox" checked={value.jst} onChange={(e) => onChange({ jst: e.target.checked })} />
            {t("buyer.jst")}
          </label>
          <label>
            <input type="checkbox" checked={value.gv} onChange={(e) => onChange({ gv: e.target.checked })} />
            {t("buyer.gv")}
          </label>
        </div>
      )}
    </div>
  );
}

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
  return (
    <div className="vies wide">
      <button type="button" onClick={check} disabled={state === "busy" || !buyer.kodUE || !buyer.nrVatUE}>
        {state === "busy" ? t("buyer.viesBusy") : t("buyer.vies")}
      </button>
      <div role="status">
        {result && (
          <>
            <p className={result.valid ? "ok" : "field-error"}>
              {t(result.valid ? "buyer.viesValid" : "buyer.viesInvalid")}
            </p>
            {result.name && (
              <p>
                {result.name}, {result.address.replaceAll("\n", ", ")}{" "}
                <button
                  type="button"
                  className="link"
                  onClick={() => {
                    const [addressL1, ...rest] = result.address.split("\n");
                    onUse({ name: result.name, addressL1, addressL2: rest.join(", ") });
                  }}
                >
                  {t("buyer.viesUse")}
                </button>
              </p>
            )}
          </>
        )}
        {typeof state === "object" && "error" in state && <p className="field-error">{state.error}</p>}
      </div>
    </div>
  );
}
