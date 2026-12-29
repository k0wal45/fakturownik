import { useState, type FormEvent } from "react";
import { api, ApiError } from "../../api";
import CountrySelect from "../../components/CountrySelect";
import { useT } from "../../i18n";
import { firstErrors, focusFirstError } from "../../lib/form";
import { sellerSchema } from "../../lib/schema";
import type { Country, Seller } from "../../types";
import { Button, Field, Fields, Flex, Input, Select, SplitSection, Text } from "../../ui";
import styles from "./SellerForm.module.css";

type Props = { initial: Seller; countries: Country[]; onError: (e: unknown) => void };

/** Dane, kontakt i rachunek sprzedawcy, zapisywane jednym przyciskiem. */
export default function SellerForm({ initial, countries, onError }: Props) {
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
    <Flex asChild direction="column" gap={32}>
      <form onSubmit={submit} noValidate>
        <SplitSection title={t("seller.data")} text={t("seller.hint")}>
          <Fields>
            <Field label={t("seller.nip")} error={errors.nip} hint={t("seller.nipHint")} span={4}>
              <Input inputMode="numeric" {...text("nip")} />
            </Field>
            <Field label={t("seller.vatStatus")} error={errors.vatStatus} hint={t("seller.vatStatusHint")} span={8}>
              <Select
                value={seller.vatStatus}
                onChange={(e) => {
                  setSeller({ ...seller, vatStatus: e.target.value === "EXEMPT" ? "EXEMPT" : "ACTIVE_VAT" });
                  setState("idle");
                }}
              >
                <option value="ACTIVE_VAT">{t("seller.active")}</option>
                <option value="EXEMPT">{t("seller.exempt")}</option>
              </Select>
            </Field>
            <Field label={t("seller.name")} error={errors.name}>
              <Input {...text("name")} />
            </Field>
            <Field label={t("party.address1")} error={errors.addressL1} hint={t("party.address1Hint")} span={5}>
              <Input {...text("addressL1")} />
            </Field>
            <Field
              label={t("party.address2")}
              error={errors.addressL2}
              hint={t("party.address2Hint")}
              optional
              span={4}
            >
              <Input {...text("addressL2")} />
            </Field>
            <Field label={t("party.country")} error={errors.countryCode} span={3}>
              <CountrySelect countries={countries} {...text("countryCode")} />
            </Field>
          </Fields>
        </SplitSection>
        <SplitSection title={t("seller.contact")} text={t("seller.contactHint")}>
          <Fields>
            <Field label={t("party.email")} error={errors.email} optional span={6}>
              <Input type="email" {...text("email")} />
            </Field>
            <Field label={t("party.phone")} error={errors.phone} optional span={6}>
              <Input type="tel" {...text("phone")} />
            </Field>
          </Fields>
        </SplitSection>
        <SplitSection title={t("seller.bank")} text={t("seller.bankHint")}>
          <Fields>
            <Field label={t("party.iban")} error={errors.iban} optional>
              <Input {...text("iban")} />
            </Field>
            <Field label={t("party.swift")} error={errors.swift} optional span={4}>
              <Input {...text("swift")} />
            </Field>
            <Field label={t("party.bankName")} error={errors.bankName} optional span={8}>
              <Input {...text("bankName")} />
            </Field>
          </Fields>
        </SplitSection>
        <Flex align="center" gap={8} wrap className={styles.actions}>
          <Button type="submit" variant="solid" disabled={state === "busy"}>
            {state === "busy" ? t("common.saving") : t("common.save")}
          </Button>
          <Text as="p" color="accent" weight="bold" role="status">
            {state === "saved" && t("common.saved")}
          </Text>
        </Flex>
      </form>
    </Flex>
  );
}
