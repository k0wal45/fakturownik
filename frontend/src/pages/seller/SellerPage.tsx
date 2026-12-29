import { api } from "../../api";
import Loading from "../../components/Loading";
import PageHeader from "../../components/PageHeader";
import { useT } from "../../i18n";
import { emptySeller } from "../../lib/invoice";
import { useLoad } from "../../lib/useLoad";
import type { Dictionaries } from "../../types";
import SellerForm from "./SellerForm";

type Props = { dict: Dictionaries; onError: (e: unknown) => void };

export default function SellerPage({ dict, onError }: Props) {
  const t = useT();
  const { data } = useLoad(api.seller, onError);
  if (data === undefined) return <Loading />;
  return (
    <>
      <PageHeader title={t("seller.title")} />
      <SellerForm initial={data ?? emptySeller} countries={dict.countries} onError={onError} />
    </>
  );
}
