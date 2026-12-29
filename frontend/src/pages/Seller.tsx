import { useState, type FormEvent } from "react";
import { api, ApiError } from "../api";
import CountrySelect from "../components/CountrySelect";
import Field from "../components/Field";
import { useT } from "../i18n";
import { firstErrors, focusFirstError } from "../lib/form";
import { emptySeller } from "../lib/invoice";
import { sellerSchema } from "../lib/schema";
import { useLoad } from "../lib/useLoad";
import type { Dictionaries, Seller } from "../types";

type Props = { dict: Dictionaries; onError: (e: unknown) => void };

export default function SellerPage({ dict, onError }: Props) {
  const t = useT();
  const { data } = useLoad(api.seller, onError);
  if (data === undefined) return <p className="muted">{t("app.loading")}</p>;
  return <SellerForm initial={data ?? emptySeller} dict={dict} onError={onError} />;
}

function SellerForm({ initial, dict, onError }: Props & { initial: Seller }) {
  const t = useT();
  const [seller, setSeller] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [state, setState] = useState<"idle" | "busy" | "saved">("idle");

  const text = (field: Exclude<keyof Seller, "vatStatus">) => ({
    value: seller[field],
    onChange: (e: { target: { value: string } }) => {
      setSeller({ ...seller, [field]: e.target.value });
      setState("idle");
    },
  });

  async function submit(e: FormEvent) {
    e.preventDefault();
    const parsed = sellerSchema(t).safeParse(seller);
    if (!parsed.success) {
      setErrors(firstErrors(parsed.error));
      focusFirstError();
      return;
    }
    setErrors({});
    setState("busy");
    try {
      setSeller(await api.saveSeller(parsed.data));
      setState("saved");
    } catch (err) {
      setState("idle");
      if (err instanceof ApiError && err.status === 422) {
        setErrors(err.fields);
        focusFirstError();
      } else onError(err);
    }
  }

  return (
    <main className="narrow">
      <form className="card form" onSubmit={submit} noValidate>
        <h1>{t("seller.title")}</h1>
        <p className="muted">{t("seller.hint")}</p>
        <div className="grid">
          <Field label={t("seller.nip")} error={errors.nip}>
            {(p) => <input {...p} inputMode="numeric" {...text("nip")} />}
          </Field>
          <Field label={t("seller.vatStatus")} error={errors.vatStatus}>
            {(p) => (
              <select
                {...p}
                value={seller.vatStatus}
                onChange={(e) => {
                  setSeller({ ...seller, vatStatus: e.target.value === "EXEMPT" ? "EXEMPT" : "ACTIVE_VAT" });
                  setState("idle");
                }}
              >
                <option value="ACTIVE_VAT">{t("seller.active")}</option>
                <option value="EXEMPT">{t("seller.exempt")}</option>
              </select>
            )}
          </Field>
          <Field label={t("seller.name")} error={errors.name} wide>
            {(p) => <input {...p} {...text("name")} />}
          </Field>
          <Field label={t("party.address1")} error={errors.addressL1} hint={t("party.address1Hint")}>
            {(p) => <input {...p} {...text("addressL1")} />}
          </Field>
          <Field label={t("party.address2")} error={errors.addressL2} hint={t("party.address2Hint")}>
            {(p) => <input {...p} {...text("addressL2")} />}
          </Field>
          <Field label={t("party.country")} error={errors.countryCode} wide>
            {(p) => <CountrySelect {...p} countries={dict.countries} {...text("countryCode")} />}
          </Field>
          <Field label={t("party.email")} error={errors.email} hint={t("common.optional")}>
            {(p) => <input {...p} type="email" {...text("email")} />}
          </Field>
          <Field label={t("party.phone")} error={errors.phone} hint={t("common.optional")}>
            {(p) => <input {...p} type="tel" {...text("phone")} />}
          </Field>
        </div>
        <h2>{t("seller.bank")}</h2>
        <div className="grid">
          <Field label={t("party.iban")} error={errors.iban} wide>
            {(p) => <input {...p} {...text("iban")} />}
          </Field>
          <Field label={t("party.swift")} error={errors.swift}>
            {(p) => <input {...p} {...text("swift")} />}
          </Field>
          <Field label={t("party.bankName")} error={errors.bankName}>
            {(p) => <input {...p} {...text("bankName")} />}
          </Field>
        </div>
        <button className="primary" disabled={state === "busy"}>
          {state === "busy" ? t("common.saving") : t("common.save")}
        </button>
        <p role="status" className="ok">
          {state === "saved" && t("common.saved")}
        </p>
      </form>
    </main>
  );
}
