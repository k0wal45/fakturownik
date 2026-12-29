import { useCallback, useEffect, useState, type FormEvent } from "react";
import { api, ApiError, type CostList } from "../api";
import Field from "../components/Field";
import MonthNav from "../components/MonthNav";
import { useConfirm } from "../components/useConfirm";
import { useT } from "../i18n";
import { formatDate, todayISO } from "../lib/dates";
import { focusFirstError } from "../lib/form";
import { formatGrosze, parseToGrosze } from "../lib/money";

type Props = { onError: (e: unknown) => void; onLoaded: () => void };

export default function Costs({ onError, onLoaded }: Props) {
  const t = useT();
  const [month, setMonth] = useState(() => todayISO().slice(0, 7));
  const [data, setData] = useState<CostList | null>(null);
  const { ask, dialog } = useConfirm();

  const load = useCallback(async () => {
    try {
      setData(await api.costs(month));
      onLoaded();
    } catch (e) {
      onError(e);
    }
  }, [month, onError, onLoaded]);

  useEffect(() => {
    let current = true;
    api.costs(month).then(
      (res) => {
        if (!current) return;
        setData(res);
        onLoaded();
      },
      (e: unknown) => {
        if (current) onError(e);
      },
    );
    return () => {
      current = false;
    };
  }, [month, onError, onLoaded]);

  async function remove(id: number, name: string) {
    const confirmed = await ask({
      title: t("costs.deleteTitle"),
      text: t("costs.deleteText", { name }),
      action: t("costs.deleteAction"),
    });
    if (!confirmed) return;
    try {
      await api.deleteCost(id);
      await load();
    } catch (e) {
      onError(e);
    }
  }

  return (
    <>
      <div className="title-row">
        <h1>{t("costs.title")}</h1>
        <MonthNav month={month} onChange={setMonth} />
      </div>

      {data && (
        <CostForm
          categories={data.categories}
          onSaved={(date) => {
            const m = date.slice(0, 7);
            if (m !== month) setMonth(m);
            else void load();
          }}
          onError={onError}
        />
      )}

      <section className="block">
        <div className="block-head">
          <h2>{t("costs.items", { count: data?.items.length ?? 0 })}</h2>
          <p className="costs-total">
            {t("costs.total")} <strong>{data ? formatGrosze(data.total) : "—"}</strong>
          </p>
        </div>
        {data && data.items.length === 0 && <p className="muted">{t("costs.empty")}</p>}
        {data && data.items.length > 0 && (
          <table className="cards costs" role="table">
            <thead role="rowgroup">
              <tr role="row">
                <th role="columnheader">{t("costs.date")}</th>
                <th role="columnheader">{t("costs.description")}</th>
                <th role="columnheader">{t("costs.category")}</th>
                <th role="columnheader" className="amount">
                  {t("costs.gross")}
                </th>
                <th role="columnheader">
                  <span className="visually-hidden">{t("common.actions")}</span>
                </th>
              </tr>
            </thead>
            <tbody role="rowgroup">
              {data.items.map((c) => (
                <tr key={c.id} role="row">
                  <td role="cell" className="date">
                    {formatDate(c.date)}
                  </td>
                  <th role="rowheader">{c.description}</th>
                  <td role="cell" className="category">
                    {c.category}
                  </td>
                  <td role="cell" className="amount">
                    <strong>{formatGrosze(c.amount)}</strong>
                  </td>
                  <td role="cell" className="row-actions">
                    <button
                      type="button"
                      className="small quiet danger"
                      onClick={() => remove(c.id, c.description)}
                      aria-label={t("costs.deleteItem", { name: c.description })}
                    >
                      {t("costs.delete")}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
      {dialog}
    </>
  );
}

function CostForm({
  categories,
  onSaved,
  onError,
}: {
  categories: string[];
  onSaved: (date: string) => void;
  onError: (e: unknown) => void;
}) {
  const t = useT();
  const [date, setDate] = useState(todayISO);
  const [description, setDescription] = useState("");
  const [category, setCategory] = useState(categories[0] ?? "");
  const [amount, setAmount] = useState("");
  const [amountError, setAmountError] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    const grosze = parseToGrosze(amount);
    setError("");
    setAmountError("");
    if (grosze === null || grosze <= 0) {
      setAmountError(t("costs.badAmount"));
      focusFirstError();
      return;
    }
    setBusy(true);
    try {
      await api.createCost({ date, description: description.trim(), category, amount: grosze });
      setDescription("");
      setAmount("");
      onSaved(date);
    } catch (err) {
      if (err instanceof ApiError && err.status === 400) setError(err.message);
      else onError(err);
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="block" onSubmit={submit}>
      <h2>{t("costs.add")}</h2>
      {error && (
        <div className="alert" role="alert">
          {error}
        </div>
      )}
      <div className="fields">
        <Field label={t("costs.date")} span={2} half>
          {(p) => <input {...p} type="date" required value={date} onChange={(e) => setDate(e.target.value)} />}
        </Field>
        <Field label={t("costs.amount")} error={amountError} span={2} half>
          {(p) => (
            <input
              {...p}
              inputMode="decimal"
              placeholder="0,00"
              required
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
            />
          )}
        </Field>
        <Field label={t("costs.description")} span={4}>
          {(p) => (
            <input
              {...p}
              required
              maxLength={200}
              placeholder={t("costs.descriptionHint")}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          )}
        </Field>
        <Field label={t("costs.category")} span={2}>
          {(p) => (
            <select {...p} value={category} onChange={(e) => setCategory(e.target.value)}>
              {categories.map((k) => (
                <option key={k}>{k}</option>
              ))}
            </select>
          )}
        </Field>
        <div className="cell action span-2">
          <button className="primary" disabled={busy}>
            {busy ? t("costs.saving") : t("costs.submit")}
          </button>
        </div>
      </div>
    </form>
  );
}
