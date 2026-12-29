import { useCallback, useEffect, useState, type FormEvent } from "react";
import { api, ApiError, type CostList } from "../api";
import { useLang, useT } from "../i18n";
import { formatDate, shiftMonth, todayISO } from "../lib/dates";
import { formatGrosze, parseToGrosze } from "../lib/money";

type Props = { onError: (e: unknown) => void; onLoaded: () => void };

export default function Costs({ onError, onLoaded }: Props) {
  const t = useT();
  const lang = useLang();
  const [month, setMonth] = useState(() => todayISO().slice(0, 7));
  const [data, setData] = useState<CostList | null>(null);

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
    if (!confirm(t("costs.deleteConfirm", { name }))) return;
    try {
      await api.deleteCost(id);
      await load();
    } catch (e) {
      onError(e);
    }
  }

  const [year, monthIndex] = month.split("-").map(Number);
  const monthLabel = new Date(year, monthIndex - 1, 1).toLocaleDateString(lang === "en" ? "en-GB" : "pl-PL", {
    month: "long",
    year: "numeric",
  });

  return (
    <main className="stack narrow">
      <h1>{t("costs.title")}</h1>
      <section className="card summary">
        <div className="month-nav">
          <button aria-label={t("costs.prevMonth")} onClick={() => setMonth(shiftMonth(month, -1))}>
            ‹
          </button>
          <label className="month-picker">
            <span className="month-name">{monthLabel}</span>
            <input
              type="month"
              value={month}
              onChange={(e) => e.target.value && setMonth(e.target.value)}
              aria-label={t("costs.pickMonth")}
            />
          </label>
          <button aria-label={t("costs.nextMonth")} onClick={() => setMonth(shiftMonth(month, 1))}>
            ›
          </button>
        </div>
        <div className="total">
          <span className="muted">{t("costs.total")}</span>
          <strong>{data ? formatGrosze(data.total) : "—"}</strong>
        </div>
      </section>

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

      <section className="card">
        <h2>{t("costs.items", { count: data?.items.length ?? 0 })}</h2>
        {data && data.items.length === 0 && <p className="muted">{t("costs.empty")}</p>}
        <ul className="costs">
          {data?.items.map((c) => (
            <li key={c.id}>
              <div className="cost-main">
                <span className="cost-desc">{c.description}</span>
                <span className="cost-meta">
                  {formatDate(c.date)} · {c.category}
                </span>
              </div>
              <span className="cost-amount">{formatGrosze(c.amount)}</span>
              <button
                className="danger"
                onClick={() => remove(c.id, c.description)}
                aria-label={t("costs.deleteItem", { name: c.description })}
              >
                {t("costs.delete")}
              </button>
            </li>
          ))}
        </ul>
      </section>
    </main>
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
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    const grosze = parseToGrosze(amount);
    if (grosze === null || grosze <= 0) {
      setError(t("costs.badAmount"));
      return;
    }
    setBusy(true);
    setError("");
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
    <form className="card form" onSubmit={submit}>
      <h2>{t("costs.add")}</h2>
      <div className="grid">
        <label>
          {t("costs.date")}
          <input type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
        </label>
        <label>
          {t("costs.amount")}
          <input
            inputMode="decimal"
            placeholder="0,00"
            required
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
          />
        </label>
        <label className="wide">
          {t("costs.description")}
          <input
            required
            maxLength={200}
            placeholder={t("costs.descriptionHint")}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </label>
        <label className="wide">
          {t("costs.category")}
          <select value={category} onChange={(e) => setCategory(e.target.value)}>
            {categories.map((k) => (
              <option key={k}>{k}</option>
            ))}
          </select>
        </label>
      </div>
      {error && (
        <div className="alert" role="alert">
          {error}
        </div>
      )}
      <button className="primary" disabled={busy}>
        {busy ? t("costs.saving") : t("costs.submit")}
      </button>
    </form>
  );
}
