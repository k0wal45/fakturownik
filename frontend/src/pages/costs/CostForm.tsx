import { useState, type FormEvent } from "react";
import { api, ApiError } from "../../api";
import ErrorMessage from "../../components/ErrorMessage";
import { useT } from "../../i18n";
import { todayISO } from "../../lib/dates";
import { focusFirstError } from "../../lib/form";
import { parseToGrosze } from "../../lib/money";
import { Button, CellAction, Field, Fields, Flex, Input, Section, Select } from "../../ui";

type Props = { categories: string[]; onSaved: (date: string) => void; onError: (e: unknown) => void };

/** Dodawanie kosztu w jednym wierszu. Po zapisie data i kategoria zostają, bo kolejny koszt często ma takie same. */
export default function CostForm({ categories, onSaved, onError }: Props) {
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
    <Section title={t("costs.add")}>
      <Flex asChild direction="column" gap={10}>
        <form onSubmit={submit}>
          <ErrorMessage messages={[error]} />
          <Fields>
            <Field label={t("costs.date")} span={2} half>
              <Input type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
            </Field>
            <Field label={t("costs.amount")} error={amountError} span={2} half>
              <Input
                inputMode="decimal"
                placeholder="0,00"
                required
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
              />
            </Field>
            <Field label={t("costs.description")} span={4}>
              <Input
                required
                maxLength={200}
                placeholder={t("costs.descriptionHint")}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </Field>
            <Field label={t("costs.category")} span={2}>
              <Select value={category} onChange={(e) => setCategory(e.target.value)}>
                {categories.map((k) => (
                  <option key={k}>{k}</option>
                ))}
              </Select>
            </Field>
            <CellAction span={2}>
              <Button type="submit" variant="solid" disabled={busy}>
                {busy ? t("costs.saving") : t("costs.submit")}
              </Button>
            </CellAction>
          </Fields>
        </form>
      </Flex>
    </Section>
  );
}
