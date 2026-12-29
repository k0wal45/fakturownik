import type { ReactNode } from "react";

/** Sekcja strony: tytuł z objaśnieniem w lewej kolumnie, treść w prawej. */
export default function Split({ title, text, children }: { title: string; text?: ReactNode; children: ReactNode }) {
  return (
    <section className="split">
      <div className="split-head">
        <h2>{title}</h2>
        {text}
      </div>
      <div className="split-body">{children}</div>
    </section>
  );
}
