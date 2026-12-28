import { FormEvent, useCallback, useEffect, useState } from "react";
import { ApiError, api, CostList } from "./api";
import { formatGrosze, parseToGrosze } from "./money";

function pad(n: number) {
  return String(n).padStart(2, "0");
}
function todayISO() {
  const d = new Date();
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}
function shiftMonth(month: string, delta: number) {
  const [y, m] = month.split("-").map(Number);
  const d = new Date(y, m - 1 + delta, 1);
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}`;
}
function monthLabel(month: string) {
  const [y, m] = month.split("-").map(Number);
  return new Date(y, m - 1, 1).toLocaleDateString("pl-PL", { month: "long", year: "numeric" });
}
function formatDate(iso: string) {
  const [y, m, d] = iso.split("-");
  return `${d}.${m}.${y}`;
}

export default function App() {
  // null = jeszcze nie wiemy, czy sesja jest ważna
  const [authed, setAuthed] = useState<boolean | null>(null);
  const [month, setMonth] = useState(() => todayISO().slice(0, 7));
  const [data, setData] = useState<CostList | null>(null);
  const [error, setError] = useState("");

  const handleError = useCallback((e: unknown) => {
    if (e instanceof ApiError && e.status === 401) {
      setAuthed(false);
      setData(null);
      return;
    }
    setError(e instanceof Error ? e.message : "Nieznany błąd");
  }, []);

  const load = useCallback(async () => {
    try {
      const res = await api.list(month);
      setData(res);
      setAuthed(true);
      setError("");
    } catch (e) {
      handleError(e);
    }
  }, [month, handleError]);

  useEffect(() => {
    if (authed !== false) load();
  }, [load, authed]);

  if (authed === null) return <div className="center muted">Ładowanie…</div>;
  if (!authed) return <Login onSuccess={() => setAuthed(true)} />;

  async function logout() {
    try {
      await api.logout();
    } finally {
      setAuthed(false);
      setData(null);
    }
  }

  async function remove(id: number, description: string) {
    if (!confirm(`Usunąć koszt „${description}”?`)) return;
    try {
      await api.remove(id);
      await load();
    } catch (e) {
      handleError(e);
    }
  }

  return (
    <div className="page">
      <header className="topbar">
        <h1>Koszty</h1>
        <button className="link" onClick={logout}>
          Wyloguj
        </button>
      </header>

      {error && (
        <div className="alert" role="alert">
          {error}
        </div>
      )}

      <section className="card summary">
        <div className="month-nav">
          <button aria-label="Poprzedni miesiąc" onClick={() => setMonth(shiftMonth(month, -1))}>
            ‹
          </button>
          <label className="month-picker">
            <span className="month-name">{monthLabel(month)}</span>
            <input
              type="month"
              value={month}
              onChange={(e) => e.target.value && setMonth(e.target.value)}
              aria-label="Wybierz miesiąc"
            />
          </label>
          <button aria-label="Następny miesiąc" onClick={() => setMonth(shiftMonth(month, 1))}>
            ›
          </button>
        </div>
        <div className="total">
          <span className="muted">Suma kosztów brutto</span>
          <strong>{data ? formatGrosze(data.total) : "—"}</strong>
        </div>
      </section>

      {data && (
        <CostForm
          categories={data.categories}
          onSaved={(date) => {
            const m = date.slice(0, 7);
            if (m !== month) setMonth(m);
            else load();
          }}
          onError={handleError}
        />
      )}

      <section className="card">
        <h2>Pozycje ({data?.items.length ?? 0})</h2>
        {data && data.items.length === 0 && <p className="muted">Brak kosztów w tym miesiącu.</p>}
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
              <button className="danger" onClick={() => remove(c.id, c.description)} aria-label={`Usuń ${c.description}`}>
                Usuń
              </button>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}

function Login({ onSuccess }: { onSuccess: () => void }) {
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api.login(password);
      onSuccess();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Błąd logowania");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="center">
      <form className="card login" onSubmit={submit}>
        <h1>Fakturownik</h1>
        <label>
          Hasło
          <input
            type="password"
            autoComplete="current-password"
            autoFocus
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>
        {error && (
          <div className="alert" role="alert">
            {error}
          </div>
        )}
        <button className="primary" disabled={busy || !password}>
          {busy ? "Logowanie…" : "Zaloguj"}
        </button>
      </form>
    </div>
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
      setError("Podaj kwotę, np. 123,45.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      await api.create({ date, description: description.trim(), category, amount: grosze });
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
      <h2>Dodaj koszt</h2>
      <div className="grid">
        <label>
          Data
          <input type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
        </label>
        <label>
          Kwota brutto (zł)
          <input
            inputMode="decimal"
            placeholder="0,00"
            required
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
          />
        </label>
        <label className="wide">
          Opis
          <input
            required
            maxLength={200}
            placeholder="np. Papier do drukarki"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </label>
        <label className="wide">
          Kategoria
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
        {busy ? "Zapisywanie…" : "Dodaj"}
      </button>
    </form>
  );
}
