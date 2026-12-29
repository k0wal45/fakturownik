/** Do atrybutu ref: otwiera okno <dialog>, gdy tylko pojawi się na stronie. */
export function openModal(dialog: HTMLDialogElement | null) {
  if (dialog && !dialog.open) dialog.showModal();
}
