import { Callout } from "../ui";

/** Każde ostrzeżenie osobno, bez powtórzeń. */
export default function Warnings({ messages, className }: { messages: string[]; className?: string }) {
  return [...new Set(messages)].map((m) => (
    <Callout key={m} color="warning" className={className}>
      {m}
    </Callout>
  ));
}
