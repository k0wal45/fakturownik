import { useEffect, useRef, useState, type FormEvent } from "react";
import { api, ApiError } from "../../api";
import BuyerFields from "../../components/BuyerFields";
import ErrorMessage from "../../components/ErrorMessage";
import { useT } from "../../i18n";
import { firstErrors, focusFirstError } from "../../lib/form";
import { emptyBuyer } from "../../lib/invoice";
import { buyerSchema } from "../../lib/schema";
import type { Buyer, Contractor, Dictionaries } from "../../types";
import { Button, Flex, Heading, Text } from "../../ui";
import styles from "./ContractorForm.module.css";

type Props = {
  /** null: nowy kontrahent. */
  contractor: Contractor | null;
  dict: Dictionaries;
  onError: (e: unknown) => void;
  onClose: () => void;
};

export default function ContractorForm({ contractor, dict, onError, onClose }: Props) {
  const t = useT();
  const [buyer, setBuyer] = useState<Buyer>(() => {
    if (!contractor) return emptyBuyer;
    const { id, ...rest } = contractor;
    return rest;
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const form = useRef<HTMLFormElement>(null);

  useEffect(() => form.current?.querySelector("select")?.focus(), []);

  async function submit(e: FormEvent) {
    e.preventDefault();
    const parsed = buyerSchema(t).safeParse(buyer);
    if (!parsed.success) {
      setErrors(firstErrors(parsed.error));
      focusFirstError();
      return;
    }
    setBusy(true);
    setErrors({});
    setMessage("");
    try {
      await (contractor ? api.updateContractor(contractor.id, parsed.data) : api.createContractor(parsed.data));
      onClose();
    } catch (err) {
      setBusy(false);
      if (err instanceof ApiError && (err.status === 422 || err.status === 409)) {
        setErrors(err.fields);
        setMessage(err.message);
        focusFirstError();
      } else onError(err);
    }
  }

  return (
    <form ref={form} className={styles.panel} aria-labelledby="contractor-title" onSubmit={submit} noValidate>
      <Heading as="h2" id="contractor-title">
        {t(contractor ? "contractors.editTitle" : "contractors.add")}
      </Heading>
      <BuyerFields
        value={buyer}
        errors={errors}
        dict={dict}
        onChange={(patch) => setBuyer((b) => ({ ...b, ...patch }))}
      />
      <ErrorMessage messages={[message]} />
      <Flex align="center" gap={8} wrap>
        <Button type="submit" variant="solid" disabled={busy}>
          {busy ? t("common.saving") : t("common.save")}
        </Button>
        <Button onClick={onClose}>{t("common.cancel")}</Button>
      </Flex>
      {contractor && (
        <Text as="p" size="small" color="muted">
          {t("contractors.editHint")}
        </Text>
      )}
    </form>
  );
}
