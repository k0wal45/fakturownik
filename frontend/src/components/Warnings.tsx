import { Callout } from "../ui";

/** Każde ostrzeżenie osobno, bez powtórzeń. */
export default function Warnings({ messages }: { messages: string[] }) {
  return [...new Set(messages)].map((m) => (
    <Callout key={m} color="warning">
      {m}
    </Callout>
  ));
}
