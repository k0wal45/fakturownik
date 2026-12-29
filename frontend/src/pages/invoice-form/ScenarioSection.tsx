import { useFormContext } from "react-hook-form";
import CodeOptions from "../../components/CodeOptions";
import OutsideKsefWarning from "../../components/OutsideKsefWarning";
import { useT } from "../../i18n";
import type { Invoice } from "../../types";
import { CheckboxField, Field, Fields, Section, Select } from "../../ui";
import type { SectionProps } from "./types";

type Props = SectionProps & { onScenarioChange: (code: string) => void };

export default function ScenarioSection({ dict, values, onScenarioChange }: Props) {
  const t = useT();
  const { register } = useFormContext<Invoice>();
  return (
    <Section>
      <Fields>
        <Field label={t("form.scenario")} hint={t("form.scenarioHint")}>
          <Select value={values.scenario} onChange={(e) => onScenarioChange(e.target.value)}>
            <CodeOptions items={dict.scenarios} />
          </Select>
        </Field>
        <CheckboxField label={t("form.outsideKsef")} note={t("form.outsideKsefNote")} {...register("outsideKsef")} />
      </Fields>
      {values.outsideKsef && values.issueDate >= dict.ksef.onlyFrom && <OutsideKsefWarning from={dict.ksef.onlyFrom} />}
    </Section>
  );
}
