import { useState } from "react";
import { api } from "../../api";
import Loading from "../../components/Loading";
import PagedList from "../../components/PagedList";
import PageHeader from "../../components/PageHeader";
import { useT } from "../../i18n";
import { useLoad } from "../../lib/useLoad";
import { Button } from "../../ui";
import EmptyState from "./EmptyState";
import { filterInvoices, NO_FILTERS, withStatus } from "./filters";
import InvoiceFilters from "./InvoiceFilters";
import InvoiceTable from "./InvoiceTable";

export default function InvoicesPage({ onError }: { onError: (e: unknown) => void }) {
  const t = useT();
  const { data: list } = useLoad(api.invoices, onError);
  const [filters, setFilters] = useState(NO_FILTERS);
  const found = filterInvoices(list ?? [], filters);
  const shown = withStatus(found, filters.status);

  return (
    <>
      <PageHeader title={t("invoices.title")}>
        <Button asChild variant="solid">
          <a href="#/invoices/new">{t("invoices.new")}</a>
        </Button>
      </PageHeader>
      {!list && <Loading />}
      {list?.length === 0 && (
        <EmptyState title={t("invoices.empty")} text={t("invoices.emptyHint")}>
          <Button asChild variant="solid">
            <a href="#/seller">{t("invoices.fillSeller")}</a>
          </Button>
          <Button asChild>
            <a href="#/invoices/new">{t("invoices.new")}</a>
          </Button>
        </EmptyState>
      )}
      {list && list.length > 0 && (
        <>
          <InvoiceFilters invoices={list} found={found} filters={filters} onChange={setFilters} />
          <PagedList
            items={shown}
            resetKey={JSON.stringify(filters)}
            status={t("invoices.shown", { shown: shown.length, all: list.length })}
          >
            {(visible) =>
              visible.length > 0 ? (
                <InvoiceTable invoices={visible} onError={onError} />
              ) : (
                <EmptyState title={t("invoices.nothing")}>
                  <Button onClick={() => setFilters(NO_FILTERS)}>{t("invoices.clear")}</Button>
                </EmptyState>
              )
            }
          </PagedList>
        </>
      )}
    </>
  );
}
