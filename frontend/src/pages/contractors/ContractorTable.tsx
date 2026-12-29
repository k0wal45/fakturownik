import { useLang, useT } from "../../i18n";
import type { Contractor, Country } from "../../types";
import { Button, Table, Text, VisuallyHidden } from "../../ui";
import styles from "./ContractorTable.module.css";

type Props = {
  contractors: Contractor[];
  countries: Country[];
  editedId?: number;
  onEdit: (c: Contractor, button: HTMLElement) => void;
  onRemove: (c: Contractor) => void;
};

export default function ContractorTable({ contractors, countries, editedId, onEdit, onRemove }: Props) {
  const t = useT();
  return (
    <Table.Root cards className={styles.table}>
      <Table.Header>
        <Table.Row>
          <Table.ColumnHeaderCell>{t("contractors.name")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("contractors.identifier")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>{t("contractors.address")}</Table.ColumnHeaderCell>
          <Table.ColumnHeaderCell>
            <VisuallyHidden>{t("common.actions")}</VisuallyHidden>
          </Table.ColumnHeaderCell>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {contractors.map((c) => (
          <Table.Row key={c.id} selected={c.id === editedId}>
            <Table.RowHeaderCell className={styles.name}>{c.name}</Table.RowHeaderCell>
            <Table.Cell className={styles.identifier}>
              <Identifier contractor={c} countries={countries} />
            </Table.Cell>
            <Table.Cell className={styles.address}>
              <span>{c.addressL1}</span> {c.addressL2 && <span>{c.addressL2}</span>}
            </Table.Cell>
            <Table.ActionsCell className={styles.actions}>
              <Button
                variant="ghost"
                size="small"
                aria-label={`${t("common.edit")}: ${c.name}`}
                onClick={(e) => onEdit(c, e.currentTarget)}
              >
                {t("common.edit")}
              </Button>
              <Button
                variant="quiet"
                size="small"
                color="danger"
                aria-label={`${t("common.delete")}: ${c.name}`}
                onClick={() => onRemove(c)}
              >
                {t("common.delete")}
              </Button>
            </Table.ActionsCell>
          </Table.Row>
        ))}
      </Table.Body>
    </Table.Root>
  );
}

/** Numer i pod nim jego rodzaj, a dla firmy spoza Unii kraj, który go nadał. */
function Identifier({ contractor: c, countries }: { contractor: Contractor; countries: Country[] }) {
  const t = useT();
  const lang = useLang();
  const country = countries.find((k) => k.code === c.idCountry)?.label[lang];
  const [number, kind] = {
    PL_NIP: [c.nip, "NIP"],
    EU_VAT: [`${c.kodUE} ${c.nrVatUE}`, t("contractors.vatUe")],
    OTHER_ID: [c.nrId, country],
    NONE: ["—", ""],
  }[c.idType];
  return (
    <>
      {number}{" "}
      {kind && (
        <Text size="small" color="muted">
          {kind}
        </Text>
      )}
    </>
  );
}
