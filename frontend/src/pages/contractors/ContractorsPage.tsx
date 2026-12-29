import { useEffect, useRef, useState } from "react";
import { api } from "../../api";
import PagedList from "../../components/PagedList";
import PageHeader from "../../components/PageHeader";
import { useConfirm } from "../../components/useConfirm";
import { useT } from "../../i18n";
import { useLoad } from "../../lib/useLoad";
import type { Contractor, Dictionaries } from "../../types";
import { Button, Text } from "../../ui";
import { cx } from "../../ui/cx";
import ContractorForm from "./ContractorForm";
import ContractorTable from "./ContractorTable";
import styles from "./ContractorsPage.module.css";

type Props = { dict: Dictionaries; onError: (e: unknown) => void };

/** Lista, a obok niej formularz dodawania albo edycji. Na wąskim ekranie formularz zastępuje listę. */
export default function ContractorsPage({ dict, onError }: Props) {
  const t = useT();
  const { data: list, reload } = useLoad(api.contractors, onError);
  const [edited, setEdited] = useState<Contractor | "new" | null>(null);
  const opener = useRef<HTMLElement>(null);
  const { ask, dialog } = useConfirm();
  const contractor = edited === "new" ? null : edited;

  // dopiero po zamknięciu formularza: na telefonie lista jest pod nim ukryta
  useEffect(() => {
    if (!edited) opener.current?.focus();
  }, [edited]);

  function open(what: Contractor | "new", button: HTMLElement) {
    opener.current = button;
    setEdited(what);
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
      <PageHeader title={t("contractors.title")}>
        <Button variant="solid" onClick={(e) => open("new", e.currentTarget)}>
          {t("contractors.add")}
        </Button>
      </PageHeader>
      <div className={cx(styles.page, edited !== null && styles.editing)}>
        <div className={styles.list}>
          {list?.length === 0 && (
            <Text as="p" color="muted">
              {t("contractors.empty")}
            </Text>
          )}
          {list && list.length > 0 && (
            <PagedList items={list}>
              {(visible) => (
                <ContractorTable
                  contractors={visible}
                  countries={dict.countries}
                  editedId={contractor?.id}
                  onEdit={open}
                  onRemove={remove}
                />
              )}
            </PagedList>
          )}
        </div>
        {edited && (
          <ContractorForm
            key={contractor?.id ?? "new"}
            contractor={contractor}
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
