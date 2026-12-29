import { useState } from "react";
import { api, ApiError } from "../api";
import { useT } from "../i18n";
import type { Buyer, ViesResult } from "../types";
import { Button, Callout, Cell, CellAction } from "../ui";
import styles from "./ViesCheck.module.css";

type Props = { buyer: Buyer; onUse: (patch: Partial<Buyer>) => void };

/** Sprawdzenie numeru VAT UE: przycisk i wynik jako kolejne komórki siatki. */
export default function ViesCheck({ buyer, onUse }: Props) {
  const t = useT();
  const [state, setState] = useState<"idle" | "busy" | ViesResult | { error: string }>("idle");

  async function check() {
    setState("busy");
    try {
      setState(await api.vies(buyer.kodUE, buyer.nrVatUE));
    } catch (e) {
      setState({ error: e instanceof ApiError ? (Object.values(e.fields)[0] ?? e.message) : t("error.unknown") });
    }
  }

  function use({ name, address }: ViesResult) {
    const [addressL1, ...rest] = address.split("\n");
    onUse({ name, addressL1, addressL2: rest.join(", ") });
  }

  const result = typeof state === "object" && "valid" in state ? state : null;
  const error = typeof state === "object" && "error" in state ? state.error : "";
  return (
    <>
      <CellAction span={4}>
        <Button onClick={check} disabled={state === "busy" || !buyer.kodUE || !buyer.nrVatUE}>
          {state === "busy" ? t("buyer.viesBusy") : t("buyer.vies")}
        </Button>
      </CellAction>
      <div className={styles.result} role="status">
        {result && (
          <Cell className={styles.cell}>
            <Callout className={styles.message} color={result.valid ? "accent" : "danger"}>
              <p>
                <strong>{t(result.valid ? "buyer.viesValid" : "buyer.viesInvalid")}</strong>
                {result.name && ` ${result.name}, ${result.address.replaceAll("\n", ", ")}`}
              </p>
              {result.name && (
                <Button variant="ghost" size="small" onClick={() => use(result)}>
                  {t("buyer.viesUse")}
                </Button>
              )}
            </Callout>
          </Cell>
        )}
        {error && (
          <Cell className={styles.cell}>
            <Callout className={styles.message} color="danger">
              {error}
            </Callout>
          </Cell>
        )}
      </div>
    </>
  );
}
