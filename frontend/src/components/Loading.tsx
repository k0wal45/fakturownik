import { useT } from "../i18n";
import { Text } from "../ui";

export default function Loading() {
  const t = useT();
  return (
    <Text as="p" color="muted">
      {t("app.loading")}
    </Text>
  );
}
