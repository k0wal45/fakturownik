import { useId, useRef, useState } from "react";
import { useT } from "../i18n";
import { openModal } from "../lib/dialog";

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
  const id = useId();
  const confirmed = useRef(false);
  // close() oddaje fokus przyciskowi, który otworzył okno
  const close = (button: HTMLElement) => button.closest("dialog")?.close();
  return (
    <dialog
      ref={openModal}
      aria-labelledby={`${id}-title`}
      aria-describedby={`${id}-text`}
      onClose={() => answer(confirmed.current)}
    >
      <div className="dialog">
        <h2 id={`${id}-title`}>{title}</h2>
        <p id={`${id}-text`}>{text}</p>
        <div className="dialog-actions">
          <button type="button" onClick={(e) => close(e.currentTarget)}>
            {t("common.cancel")}
          </button>
          <button
            type="button"
            className="destroy"
            onClick={(e) => {
              confirmed.current = true;
              close(e.currentTarget);
            }}
          >
            {action}
          </button>
        </div>
      </div>
    </dialog>
  );
}
