import { useT } from "../../i18n";
import { Link } from "../../ui";
import styles from "./KsefSteps.module.css";

/** Jak wysłać plik XML do KSeF w Aplikacji Podatnika. */
export default function KsefSteps({ appUrl }: { appUrl: string }) {
  const t = useT();
  return (
    <ol className={styles.steps}>
      <li>{t("ksef.step1")}</li>
      <li>
        {t("ksef.step2")}{" "}
        <Link external href={appUrl}>
          {new URL(appUrl).host}
        </Link>
      </li>
      <li>{t("ksef.step3")}</li>
      <li>{t("ksef.step4")}</li>
      <li>{t("ksef.step5")}</li>
    </ol>
  );
}
