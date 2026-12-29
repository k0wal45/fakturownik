import { useLang, useT } from "../../i18n";
import type { Dictionaries, InvoiceView } from "../../types";
import { Button, DataList, Flex, Link, SplitSection, Text } from "../../ui";
import styles from "./XmlSection.module.css";

type Props = { invoice: InvoiceView; languages: Dictionaries["pdfLanguages"] };

/** Pobranie pliku XML i jego skrót, a przed wpisaniem numeru KSeF także podgląd. */
export default function XmlSection({ invoice: v, languages }: Props) {
  const t = useT();
  const lang = useLang();
  const about = v.outsideKsef ? "detail.outside" : v.hasKsefXml ? "ksef.fromKsef" : "detail.send";
  const previews = !v.outsideKsef && !v.ksefNumber;
  return (
    <SplitSection title={t("detail.file")} text={t(about)}>
      <Flex align="center" gap={8} wrap>
        <Button asChild>
          <a href={`/api/invoices/${v.id}/xml`} download>
            {t("detail.download")}
          </a>
        </Button>
        {previews && (
          <Flex align="center" wrap className={styles.previews}>
            <Text color="muted">{t("detail.previews")}</Text>
            {languages.map((l) => (
              <Link
                key={l.code}
                standalone
                external
                className={styles.preview}
                href={`/api/invoices/${v.id}/preview/${l.code}`}
                aria-label={t("detail.preview", { language: l.label[lang] })}
              >
                {l.label[lang]}
              </Link>
            ))}
          </Flex>
        )}
      </Flex>
      {previews && (
        <Text as="p" size="small" color="muted">
          {t("detail.previewHint")}
        </Text>
      )}
      <DataList.Root>
        <DataList.Item>
          <DataList.Label>{t("detail.hash")}</DataList.Label>
          <DataList.Value>{v.hash}</DataList.Value>
        </DataList.Item>
      </DataList.Root>
    </SplitSection>
  );
}
