import { useCallback, useEffect, useState } from "react";
import { api, type CostList } from "../../api";
import MonthNav from "../../components/MonthNav";
import PagedList from "../../components/PagedList";
import PageHeader from "../../components/PageHeader";
import { useConfirm } from "../../components/useConfirm";
import { useT } from "../../i18n";
import { todayISO } from "../../lib/dates";
import { formatGrosze } from "../../lib/money";
import { Section, Text } from "../../ui";
import CostForm from "./CostForm";
import CostTable from "./CostTable";
import styles from "./CostsPage.module.css";

type Props = { onError: (e: unknown) => void; onLoaded: () => void };

export default function CostsPage({ onError, onLoaded }: Props) {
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
      <PageHeader title={t("costs.title")}>
        <MonthNav month={month} onChange={setMonth} />
      </PageHeader>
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
      <Section
        title={t("costs.items", { count: data?.items.length ?? 0 })}
        aside={
          <p className={styles.total}>
            {t("costs.total")} <strong>{data ? formatGrosze(data.total) : "—"}</strong>
          </p>
        }
      >
        {data?.items.length === 0 && (
          <Text as="p" color="muted">
            {t("costs.empty")}
          </Text>
        )}
        {data && data.items.length > 0 && (
          <PagedList items={data.items} resetKey={month}>
            {(visible) => <CostTable costs={visible} onRemove={remove} />}
          </PagedList>
        )}
      </Section>
      {dialog}
    </>
  );
}
