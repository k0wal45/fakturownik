import { useT } from "../../i18n";
import type { Seller } from "../../types";
import { Callout, DataList, Link, Section } from "../../ui";
import styles from "./SellerSection.module.css";

/** Sprzedawca tylko do odczytu: dane zmienia się na stronie „Moja firma”. */
export default function SellerSection({ seller }: { seller: Seller | null }) {
  const t = useT();
  return (
    <Section
      title={t("form.seller")}
      aside={
        <Link standalone size="medium" href="#/seller">
          {t("form.sellerEdit")}
        </Link>
      }
    >
      {seller ? (
        <DataList.Root>
          <DataList.Item span={6}>
            <DataList.Label>{t("form.sellerAddress")}</DataList.Label>
            <DataList.Value>
              {seller.name}, {seller.addressL1}
              {seller.addressL2 && ", "}
              <span className={styles.unbroken}>{seller.addressL2}</span>
            </DataList.Value>
          </DataList.Item>
          <DataList.Item span={3} half>
            <DataList.Label>{t("seller.nip")}</DataList.Label>
            <DataList.Value>{seller.nip}</DataList.Value>
          </DataList.Item>
          <DataList.Item span={3} half>
            <DataList.Label>{t("seller.vatStatus")}</DataList.Label>
            <DataList.Value>{t(seller.vatStatus === "EXEMPT" ? "seller.exempt" : "seller.active")}</DataList.Value>
          </DataList.Item>
        </DataList.Root>
      ) : (
        <Callout color="danger">{t("form.sellerMissing")}</Callout>
      )}
    </Section>
  );
}
