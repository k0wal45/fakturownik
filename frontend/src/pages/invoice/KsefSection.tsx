import { useState } from "react";
import { api } from "../../api";
import { useConfirm } from "../../components/useConfirm";
import { useT } from "../../i18n";
import type { Dictionaries, InvoiceView } from "../../types";
import { Button, Callout, DataList, Dialog, Flex, Link, SplitSection } from "../../ui";
import KsefForm from "./KsefForm";
import KsefSteps from "./KsefSteps";
import styles from "./KsefSection.module.css";

type Props = {
  invoice: InvoiceView;
  ksef: Dictionaries["ksef"];
  onChange: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Instrukcja wysyłki do KSeF, a po wpisaniu numeru: numer i link weryfikacyjny. */
export default function KsefSection({ invoice, ksef, onChange, onError }: Props) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const { ask, dialog } = useConfirm();

  async function remove() {
    const confirmed = await ask({
      title: t("ksef.removeTitle"),
      text: t("ksef.removeText"),
      action: t("ksef.remove"),
    });
    if (!confirmed) return;
    try {
      onChange(await api.removeKsef(invoice.id));
    } catch (e) {
      onError(e);
    }
  }

  return (
    <SplitSection title={t("ksef.title")}>
      {ksef.env !== "prod" && <Callout color="warning">{t(`ksef.env.${ksef.env}`)}</Callout>}
      <Dialog.Root open={open} onOpenChange={setOpen}>
        {invoice.ksefNumber ? (
          <>
            <DataList.Root>
              <DataList.Item>
                <DataList.Label>{t("ksef.number")}</DataList.Label>
                <DataList.Value>{invoice.ksefNumber}</DataList.Value>
              </DataList.Item>
            </DataList.Root>
            <Flex align="center" gap={8} wrap>
              <Link standalone external weight="bold" className={styles.verify} href={invoice.qrUrl}>
                {t("ksef.verify")}
              </Link>
              {invoice.hasUpo && (
                <Button asChild variant="ghost" size="small">
                  <a href={`/api/invoices/${invoice.id}/upo`} download>
                    {t("ksef.downloadUpo")}
                  </a>
                </Button>
              )}
              <Dialog.Trigger variant="ghost" size="small">
                {t("ksef.change")}
              </Dialog.Trigger>
              <Button variant="ghost" size="small" color="danger" onClick={remove}>
                {t("ksef.remove")}
              </Button>
            </Flex>
          </>
        ) : (
          <>
            <KsefSteps appUrl={ksef.appUrl} />
            <Dialog.Trigger variant="solid">{t("ksef.enter")}</Dialog.Trigger>
          </>
        )}
        <Dialog.Content size="wide" aria-describedby={undefined}>
          <KsefForm
            invoice={invoice}
            onSaved={(v) => {
              setOpen(false);
              onChange(v);
            }}
          />
        </Dialog.Content>
      </Dialog.Root>
      {dialog}
    </SplitSection>
  );
}
