import { useT } from "../i18n";
import { formatDate } from "../lib/dates";
import { Callout } from "../ui";

/** Ostrzeżenie dla faktury poza KSeF z datą wystawienia, od której KSeF jest obowiązkowy. */
export default function OutsideKsefWarning({ from }: { from: string }) {
  const t = useT();
  return (
    <Callout color="warning" role="alert">
      <strong>{t("outside.title", { date: formatDate(from) })}</strong>
      <p>{t("outside.text")}</p>
      <p>{t("outside.exceptions")}</p>
    </Callout>
  );
}
