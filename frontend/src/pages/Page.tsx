import { useState } from "react";
import type { Dictionaries, InvoiceView } from "../types";
import BackupPage from "./backup/BackupPage";
import ContractorsPage from "./contractors/ContractorsPage";
import CostsPage from "./costs/CostsPage";
import InvoiceFormPage from "./invoice-form/InvoiceFormPage";
import InvoicePage from "./invoice/InvoicePage";
import InvoicesPage from "./invoices/InvoicesPage";
import SellerPage from "./seller/SellerPage";
import SummaryPage from "./summary/SummaryPage";

type Props = {
  /** Adres strony bez #/, np. "invoices/7/edit". */
  place: string;
  dict: Dictionaries;
  onError: (e: unknown) => void;
  onLoaded: () => void;
};

/** Wybiera stronę według adresu. */
export default function Page({ place, dict, onError, onLoaded }: Props) {
  const [section, ...rest] = place.split("/");
  switch (section) {
    case "invoices":
      return <InvoicePages rest={rest} dict={dict} onError={onError} />;
    case "costs":
      return <CostsPage onError={onError} onLoaded={onLoaded} />;
    case "summary":
      return <SummaryPage onError={onError} onLoaded={onLoaded} />;
    case "contractors":
      return <ContractorsPage dict={dict} onError={onError} />;
    case "seller":
      return <SellerPage dict={dict} onError={onError} />;
    case "backup":
      return <BackupPage ksefEnv={dict.ksef.env} onError={onError} />;
    default:
      return null;
  }
}

/** Adresy: invoices, invoices/new, invoices/{id}, invoices/{id}/edit. */
function InvoicePages({ rest, dict, onError }: { rest: string[] } & Pick<Props, "dict" | "onError">) {
  const [first, second] = rest;
  const [issued, setIssued] = useState<InvoiceView>();
  const form = { dict, onIssued: setIssued, onError };
  if (first === "new") return <InvoiceFormPage key="new" id={0} {...form} />;
  if (!first || !/^\d+$/.test(first)) return <InvoicesPage onError={onError} />;
  if (second === "edit") return <InvoiceFormPage key={first} id={Number(first)} {...form} />;
  const id = Number(first);
  const notices = issued?.id === id ? issued.warnings : [];
  return <InvoicePage key={first} id={id} dict={dict} notices={notices} onError={onError} />;
}
