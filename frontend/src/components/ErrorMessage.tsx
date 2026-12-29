import { Callout } from "../ui";

/** Komunikaty o nieudanym działaniu, od razu czytane przez czytnik ekranu. Bez komunikatów nic nie pokazuje. */
export default function ErrorMessage({ messages, className }: { messages: string[]; className?: string }) {
  const texts = [...new Set(messages.filter(Boolean))];
  if (texts.length === 0) return null;
  return (
    <Callout color="danger" role="alert" className={className}>
      {texts.map((m) => (
        <p key={m}>{m}</p>
      ))}
    </Callout>
  );
}
