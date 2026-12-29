import { useCallback, useState } from "react";
import { api } from "../../api";
import DuplicateButton from "../../components/DuplicateButton";
import Loading from "../../components/Loading";
import PageHeader from "../../components/PageHeader";
import Stage from "../../components/Stage";
import { useConfirm } from "../../components/useConfirm";
import Warnings from "../../components/Warnings";
import { useT } from "../../i18n";
import { navigate } from "../../lib/route";
import { useLoad } from "../../lib/useLoad";
import type { Dictionaries } from "../../types";
import { Button, Flex, Heading, Link } from "../../ui";
import InvoiceFacts from "./InvoiceFacts";
import KsefSection from "./KsefSection";
import PdfSection from "./PdfSection";
import XmlSection from "./XmlSection";
import styles from "./InvoicePage.module.css";

/** notices: ostrzeżenia z wystawienia, których sama faktura już nie zawiera. */
type Props = { id: number; dict: Dictionaries; notices: string[]; onError: (e: unknown) => void };

export default function InvoicePage({ id, dict, notices, onError }: Props) {
  const t = useT();
  const load = useCallback(() => api.invoice(id), [id]);
  const { data: v, setData } = useLoad(load, onError);
  const [busy, setBusy] = useState(false);
  const { ask, dialog } = useConfirm();
  if (!v) return <Loading />;

  const number = v.number || t("invoices.noNumber");
  const draft = v.status === "DRAFT";
  const editable = v.ksefNumber === "";

  async function remove() {
    const text = draft ? "detail.deleteDraftText" : v?.files.length ? "detail.deletePdfText" : "detail.deleteText";
    const confirmed = await ask({
      title: t("detail.deleteTitle", { number }),
      text: t(text),
      action: t("detail.deleteAction"),
    });
    if (!confirmed) return;
    setBusy(true);
    try {
      await api.deleteInvoice(id);
      navigate("invoices");
    } catch (e) {
      onError(e);
      setBusy(false);
    }
  }

  return (
    <>
      <Link standalone size="medium" href="#/invoices">
        {t("common.back")}
      </Link>
      <PageHeader
        title={
          <Flex align="center" wrap className={styles.title}>
            <Heading as="h1">{t("detail.title", { number })}</Heading>
            <Stage invoice={v} />
          </Flex>
        }
      >
        <Flex align="center" gap={8} wrap>
          {editable && (
            <Button asChild>
              <a href={`#/invoices/${id}/edit`}>{t("common.edit")}</a>
            </Button>
          )}
          <DuplicateButton id={id} onError={onError} />
          {editable && (
            <Button color="danger" disabled={busy} onClick={remove}>
              {t("common.delete")}
            </Button>
          )}
        </Flex>
      </PageHeader>
      <InvoiceFacts invoice={v} />
      <Warnings messages={[...notices, ...v.warnings]} />
      {!draft && (
        <Flex direction="column" gap={32} className={styles.sections}>
          <XmlSection invoice={v} languages={dict.pdfLanguages} />
          {!v.outsideKsef && <KsefSection invoice={v} ksef={dict.ksef} onChange={setData} onError={onError} />}
          <PdfSection invoice={v} dict={dict} onChange={setData} onError={onError} />
        </Flex>
      )}
      {dialog}
    </>
  );
}
