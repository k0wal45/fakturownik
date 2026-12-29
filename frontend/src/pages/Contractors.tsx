import { useState, type FormEvent } from "react";
import { api, ApiError } from "../api";
import BuyerFields from "../components/BuyerFields";
import { useConfirm } from "../components/useConfirm";
import { useT } from "../i18n";
import { firstErrors, focusFirstError } from "../lib/form";
import { emptyBuyer } from "../lib/invoice";
import { buyerSchema } from "../lib/schema";
import { useLoad } from "../lib/useLoad";
import type { Buyer, Contractor, Dictionaries } from "../types";

type Props = { dict: Dictionaries; onError: (e: unknown) => void };

export function buyerId(b: Buyer): string {
  switch (b.idType) {
    case "PL_NIP":
      return `NIP ${b.nip}`;
    case "EU_VAT":
      return b.kodUE + b.nrVatUE;
    case "OTHER_ID":
      return b.nrId;
    case "NONE":
      return "";
  }
}

export default function Contractors({ dict, onError }: Props) {
  const t = useT();
  const { data: list, reload } = useLoad(api.contractors, onError);
  const [edited, setEdited] = useState<Contractor | "new" | null>(null);
  const { ask, dialog } = useConfirm();

  async function remove(c: Contractor) {
    const confirmed = await ask({
      title: t("contractors.deleteTitle"),
      text: t("contractors.deleteText", { name: c.name }),
      action: t("contractors.deleteAction"),
    });
    if (!confirmed) return;
    try {
      await api.deleteContractor(c.id);
      reload();
    } catch (e) {
      onError(e);
    }
  }

  if (edited)
    return (
      <ContractorForm
        contractor={edited === "new" ? null : edited}
        dict={dict}
        onError={onError}
        onClose={() => {
          setEdited(null);
          reload();
        }}
      />
    );
  return (
    <div className="stack narrow">
      <div className="title-row">
        <h1>{t("contractors.title")}</h1>
        <button onClick={() => setEdited("new")}>{t("contractors.add")}</button>
      </div>
      <section className="card">
        {list?.length === 0 && <p className="muted">{t("contractors.empty")}</p>}
        <ul className="costs">
          {list?.map((c) => (
            <li key={c.id}>
              <div className="cost-main">
                <span className="cost-desc">{c.name}</span>
                <span className="cost-meta">{[buyerId(c), c.addressL1, c.addressL2].filter(Boolean).join(" · ")}</span>
              </div>
              <button onClick={() => setEdited(c)} aria-label={`${t("common.edit")}: ${c.name}`}>
                {t("common.edit")}
              </button>
              <button className="danger" onClick={() => remove(c)} aria-label={`${t("common.delete")}: ${c.name}`}>
                {t("common.delete")}
              </button>
            </li>
          ))}
        </ul>
      </section>
      {dialog}
    </div>
  );
}

function ContractorForm({
  contractor,
  dict,
  onError,
  onClose,
}: Props & { contractor: Contractor | null; onClose: () => void }) {
  const t = useT();
  const [buyer, setBuyer] = useState<Buyer>(() => {
    if (!contractor) return emptyBuyer;
    const { id, ...rest } = contractor;
    return rest;
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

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
    <div className="narrow">
      <form className="card form" onSubmit={submit} noValidate>
        <h1>{t(contractor ? "contractors.editTitle" : "contractors.add")}</h1>
        <BuyerFields
          value={buyer}
          errors={errors}
          dict={dict}
          onChange={(patch) => setBuyer((b) => ({ ...b, ...patch }))}
        />
        {message && (
          <div className="alert" role="alert">
            {message}
          </div>
        )}
        <div className="actions">
          <button className="primary" disabled={busy}>
            {busy ? t("common.saving") : t("common.save")}
          </button>
          <button type="button" onClick={onClose}>
            {t("common.cancel")}
          </button>
        </div>
      </form>
    </div>
  );
}
