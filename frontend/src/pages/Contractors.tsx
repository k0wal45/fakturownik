import { useEffect, useRef, useState, type FormEvent } from "react";
import { api, ApiError } from "../api";
import BuyerFields from "../components/BuyerFields";
import { useConfirm } from "../components/useConfirm";
import { useLang, useT } from "../i18n";
import { firstErrors, focusFirstError } from "../lib/form";
import { emptyBuyer } from "../lib/invoice";
import { buyerSchema } from "../lib/schema";
import { useLoad } from "../lib/useLoad";
import type { Buyer, Contractor, Dictionaries } from "../types";

type Props = { dict: Dictionaries; onError: (e: unknown) => void };

export default function Contractors({ dict, onError }: Props) {
  const t = useT();
  const { data: list, reload } = useLoad(api.contractors, onError);
  const [edited, setEdited] = useState<Contractor | "new" | null>(null);
  const opener = useRef<HTMLElement>(null);
  const { ask, dialog } = useConfirm();

  // dopiero po zamknięciu formularza: na telefonie lista jest pod nim ukryta
  useEffect(() => {
    if (!edited) opener.current?.focus();
  }, [edited]);

  function open(contractor: Contractor | "new", button: HTMLElement) {
    opener.current = button;
    setEdited(contractor);
  }

  async function remove(c: Contractor) {
    const confirmed = await ask({
      title: t("contractors.deleteTitle"),
      text: t("contractors.deleteText", { name: c.name }),
      action: t("contractors.deleteAction"),
    });
    if (!confirmed) return;
    try {
      await api.deleteContractor(c.id);
      setEdited((now) => (now !== "new" && now?.id === c.id ? null : now));
      reload();
    } catch (e) {
      onError(e);
    }
  }

  return (
    <>
      <div className="title-row">
        <h1>{t("contractors.title")}</h1>
        <button type="button" className="primary" onClick={(e) => open("new", e.currentTarget)}>
          {t("contractors.add")}
        </button>
      </div>
      <div className={edited ? "contractors editing" : "contractors"}>
        <div className="contractor-list">
          {list?.length === 0 && <p className="muted">{t("contractors.empty")}</p>}
          {list && list.length > 0 && (
            <table className="cards" role="table">
              <thead role="rowgroup">
                <tr role="row">
                  <th role="columnheader">{t("contractors.name")}</th>
                  <th role="columnheader">{t("contractors.identifier")}</th>
                  <th role="columnheader">{t("contractors.address")}</th>
                  <th role="columnheader">
                    <span className="visually-hidden">{t("common.actions")}</span>
                  </th>
                </tr>
              </thead>
              <tbody role="rowgroup">
                {list.map((c) => (
                  <tr
                    key={c.id}
                    role="row"
                    className={edited !== "new" && edited?.id === c.id ? "selected" : undefined}
                  >
                    <th role="rowheader">{c.name}</th>
                    <td role="cell" className="identifier">
                      <Identifier contractor={c} dict={dict} />
                    </td>
                    <td role="cell" className="address">
                      <span>{c.addressL1}</span> {c.addressL2 && <span>{c.addressL2}</span>}
                    </td>
                    <td role="cell" className="row-actions">
                      <button
                        type="button"
                        className="small"
                        onClick={(e) => open(c, e.currentTarget)}
                        aria-label={`${t("common.edit")}: ${c.name}`}
                      >
                        {t("common.edit")}
                      </button>
                      <button
                        type="button"
                        className="small quiet danger"
                        onClick={() => remove(c)}
                        aria-label={`${t("common.delete")}: ${c.name}`}
                      >
                        {t("common.delete")}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
        {edited && (
          <ContractorForm
            key={edited === "new" ? "new" : edited.id}
            contractor={edited === "new" ? null : edited}
            dict={dict}
            onError={onError}
            onClose={() => {
              setEdited(null);
              reload();
            }}
          />
        )}
      </div>
      {dialog}
    </>
  );
}

/** Numer i pod nim jego rodzaj, a dla firmy spoza Unii kraj, który go nadał. */
function Identifier({ contractor: c, dict }: { contractor: Contractor; dict: Dictionaries }) {
  const t = useT();
  const lang = useLang();
  const country = dict.countries.find((k) => k.code === c.idCountry)?.label[lang];
  const [number, kind] = {
    PL_NIP: [c.nip, "NIP"],
    EU_VAT: [`${c.kodUE} ${c.nrVatUE}`, t("contractors.vatUe")],
    OTHER_ID: [c.nrId, country],
    NONE: ["—", ""],
  }[c.idType];
  return (
    <>
      {number} {kind && <span className="cell-note">{kind}</span>}
    </>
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
    <form ref={form} className="panel" aria-labelledby="contractor-title" onSubmit={submit} noValidate>
      <h2 id="contractor-title">{t(contractor ? "contractors.editTitle" : "contractors.add")}</h2>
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
      {contractor && <p className="cell-note">{t("contractors.editHint")}</p>}
    </form>
  );
}
