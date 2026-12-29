import { zodResolver } from "@hookform/resolvers/zod";
import { useMemo, useState } from "react";
import { FormProvider, useForm, useWatch, type FieldPath } from "react-hook-form";
import { api, ApiError } from "../../api";
import PageHeader from "../../components/PageHeader";
import { translate, useLang, useT } from "../../i18n";
import { todayISO } from "../../lib/dates";
import { focusFirstError } from "../../lib/form";
import { applyScenario, newInvoice, toPayload } from "../../lib/invoice";
import { navigate } from "../../lib/route";
import { invoiceSchema } from "../../lib/schema";
import { usePreview } from "../../lib/usePreview";
import type { Contractor, Dictionaries, Invoice, InvoiceView, Seller } from "../../types";
import { Callout, Link } from "../../ui";
import AnnotationsSection from "./AnnotationsSection";
import BuyerSection from "./BuyerSection";
import DetailsSection from "./DetailsSection";
import ItemsSection from "./ItemsSection";
import NotesSection from "./NotesSection";
import PaymentSection from "./PaymentSection";
import ScenarioSection from "./ScenarioSection";
import SellerSection from "./SellerSection";
import SummaryPanel from "./SummaryPanel";
import styles from "./InvoiceForm.module.css";

type Props = {
  dict: Dictionaries;
  id: number;
  seller: Seller | null;
  contractors: Contractor[];
  existing: InvoiceView | null;
  /** Numer podpowiadany nowej fakturze. */
  number: string;
  onIssued: (v: InvoiceView) => void;
  onError: (e: unknown) => void;
};

/** Stan formularza, wysyłanie i błędy z serwera. Pola są w sekcjach. */
export default function InvoiceForm({ dict, id, seller, contractors, existing, number, onIssued, onError }: Props) {
  const t = useT();
  const lang = useLang();
  const schema = useMemo(() => invoiceSchema((k, p) => translate(lang, k, p), seller?.vatStatus), [lang, seller]);
  const [initial] = useState(
    () => existing?.invoice ?? newInvoice(dict.scenarios[0], dict, seller, todayISO(), number),
  );
  const form = useForm<Invoice>({
    defaultValues: initial,
    resolver: zodResolver(schema),
    shouldFocusError: false, // nie zna pól nabywcy, więc pomijałby ich błędy; robi to focusFirstError
  });
  const { isSubmitting } = form.formState;
  const values = useWatch({ control: form.control }) as Invoice;
  const preview = usePreview(values, id, lang, onError);
  const [problems, setProblems] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);

  const scenario = dict.scenarios.find((s) => s.code === values.scenario) ?? dict.scenarios[0];
  const section = { dict, values, preview };

  function changeScenario(code: string) {
    const next = dict.scenarios.find((s) => s.code === code);
    if (next) form.reset(applyScenario(form.getValues(), next, dict), { keepDefaultValues: true });
    setProblems([]);
  }

  async function send(inv: Invoice, draft: boolean) {
    setProblems([]);
    setSaving(true); // po udanym zapisie zostaje: strona i tak się zmienia
    try {
      const saved = await api.saveInvoice(toPayload(inv), id, draft);
      if (!draft) onIssued(saved);
      navigate(draft ? "invoices" : `invoices/${saved.id}`);
    } catch (e) {
      setSaving(false);
      if (!(e instanceof ApiError) || e.status !== 422) {
        onError(e);
        return;
      }
      for (const [path, message] of Object.entries(e.fields)) {
        if (path !== "seller" && path !== "items")
          form.setError(path as FieldPath<Invoice>, { type: "server", message });
      }
      setProblems([e.message, ...Object.values(e.fields), ...e.details]);
      focusFirstError();
    }
  }

  const submit = form.handleSubmit(
    (inv) => send(inv, false),
    () => {
      setProblems([t("form.hasErrors")]);
      focusFirstError();
    },
  );

  return (
    <FormProvider {...form}>
      <Link standalone size="medium" href="#/invoices">
        {t("common.back")}
      </Link>
      <PageHeader
        title={id ? t("form.editTitle", { number: existing?.number || t("invoices.noNumber") }) : t("form.newTitle")}
      />
      {existing?.status === "XML_GENERATED" && !existing.outsideKsef && (
        <Callout color="warning">{t("form.resent")}</Callout>
      )}
      <form className={styles.form} onSubmit={submit} noValidate>
        <div className={styles.main}>
          <ScenarioSection {...section} onScenarioChange={changeScenario} />
          <SellerSection seller={seller} />
          <BuyerSection {...section} contractors={contractors} />
          <DetailsSection {...section} suggestedNumber={number} onError={onError} />
          <ItemsSection {...section} scenario={scenario} />
          <NotesSection />
          <AnnotationsSection values={values} />
          <PaymentSection {...section} />
        </div>
        <SummaryPanel
          preview={preview}
          currency={values.currency}
          problems={problems}
          busy={saving || isSubmitting}
          generating={isSubmitting}
          onSaveDraft={!existing || existing.status === "DRAFT" ? () => void send(form.getValues(), true) : undefined}
        />
      </form>
    </FormProvider>
  );
}
