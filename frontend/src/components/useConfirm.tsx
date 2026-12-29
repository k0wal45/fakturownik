import { useRef, useState } from "react";
import { useT } from "../i18n";
import { Dialog } from "../ui";

/** Tytuł pyta o czynność, text nazywa jej skutek, a action to czasownik na przycisku. */
type Question = { title: string; text: string; action: string };
type Answer = (confirmed: boolean) => void;

/**
 * Okno potwierdzenia zamiast confirm(): `if (!(await ask({ … }))) return;`.
 * Strona musi wstawić zwrócony element dialog.
 */
export function useConfirm() {
  const [question, setQuestion] = useState<Question & { answer: Answer }>();
  const ask = (q: Question) => new Promise<boolean>((answer) => setQuestion({ ...q, answer }));
  const dialog = question && (
    <ConfirmDialog
      {...question}
      answer={(confirmed) => {
        setQuestion(undefined);
        question.answer(confirmed);
      }}
    />
  );
  return { ask, dialog };
}

function ConfirmDialog({ title, text, action, answer }: Question & { answer: Answer }) {
  const t = useT();
  const confirmed = useRef(false);
  return (
    <Dialog.Root open onOpenChange={() => answer(confirmed.current)}>
      <Dialog.Content>
        <div className="dialog-body">
          <Dialog.Title>{title}</Dialog.Title>
          <Dialog.Description>{text}</Dialog.Description>
          <Dialog.Actions>
            <Dialog.Close>{t("common.cancel")}</Dialog.Close>
            <Dialog.Close variant="solid" color="danger" onClick={() => (confirmed.current = true)}>
              {action}
            </Dialog.Close>
          </Dialog.Actions>
        </div>
      </Dialog.Content>
    </Dialog.Root>
  );
}
