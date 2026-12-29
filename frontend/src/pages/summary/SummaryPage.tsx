import { useCallback, useState } from "react";
import { api } from "../../api";
import Loading from "../../components/Loading";
import MonthNav from "../../components/MonthNav";
import PageHeader from "../../components/PageHeader";
import { useLang, useT } from "../../i18n";
import { todayISO } from "../../lib/dates";
import { useLoad } from "../../lib/useLoad";
import type { MonthSummary } from "../../types";
import { Button, Flex } from "../../ui";
import CostShares from "./CostShares";
import IncomeEquation from "./IncomeEquation";
import RevenueSection from "./RevenueSection";
import VatUeSection from "./VatUeSection";
import styles from "./SummaryPage.module.css";

type Props = { onError: (e: unknown) => void; onLoaded: () => void };

export default function SummaryPage({ onError, onLoaded }: Props) {
  const t = useT();
  const lang = useLang();
  const [month, setMonth] = useState(() => todayISO().slice(0, 7));
  const load = useCallback(async () => {
    const report = await api.summary(month);
    onLoaded();
    return report;
  }, [month, onLoaded]);
  const { data } = useLoad(load, onError);

  return (
    <>
      <PageHeader title={t("summary.title")}>
        <Flex align="center" gap={8} wrap>
          <MonthNav month={month} onChange={setMonth} />
          <Button asChild>
            <a href={`/api/summary/csv?${new URLSearchParams({ month, lang })}`} download>
              {t("summary.csv")}
            </a>
          </Button>
        </Flex>
      </PageHeader>
      {data?.month === month ? <Report data={data} /> : <Loading />}
    </>
  );
}

function Report({ data }: { data: MonthSummary }) {
  return (
    <>
      <IncomeEquation data={data} />
      <div className={styles.reports}>
        <RevenueSection data={data} />
        <div className={styles.pair}>
          <VatUeSection data={data} />
          <CostShares data={data} />
        </div>
      </div>
    </>
  );
}
