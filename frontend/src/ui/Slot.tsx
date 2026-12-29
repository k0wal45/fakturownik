import { Children, cloneElement, isValidElement, type HTMLAttributes } from "react";
import { cx } from "./cx";

type AnyProps = Record<string, unknown>;
type Handler = (...args: unknown[]) => void;

/** Atrybuty dziecka wygrywają, ale klasy się sumują, a zdarzenia działają oba (najpierw dziecka). */
function mergeProps(slot: AnyProps, child: AnyProps): AnyProps {
  const merged = { ...slot, ...child };
  for (const [key, value] of Object.entries(slot)) {
    const own = child[key];
    if (key === "className") merged.className = cx(value as string, own as string);
    else if (typeof value === "function" && typeof own === "function" && /^on[A-Z]/.test(key)) {
      merged[key] = (...args: unknown[]) => {
        (own as Handler)(...args);
        (value as Handler)(...args);
      };
    }
  }
  return merged;
}

/**
 * Oddaje swój wygląd i zachowanie jedynemu dziecku, zamiast tworzyć własny znacznik.
 * Na tym działa `asChild`: `<Button asChild><a href="…" /></Button>` to link o wyglądzie przycisku.
 */
export function Slot({ children, ...props }: HTMLAttributes<HTMLElement> & { ref?: unknown }) {
  const child = Children.only(children);
  if (!isValidElement<AnyProps>(child)) throw new Error("asChild wymaga jednego elementu w środku");
  return cloneElement(child, mergeProps(props, child.props));
}
