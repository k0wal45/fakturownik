import { createContext, useContext, type ComponentProps } from "react";
import { Button, type ButtonProps } from "./Button";

type Context = { value: string; onValueChange: (value: string) => void };
const ToggleGroupContext = createContext<Context | null>(null);

type RootProps<T extends string> = Omit<ComponentProps<"div">, "onChange"> & {
  /** Wciśnięty przycisk; wartość spoza grupy oznacza, że żaden nie jest wciśnięty. */
  value: T;
  onValueChange: (value: T) => void;
  "aria-label": string;
};

/** Przyciski, z których wciśnięty jest najwyżej jeden. */
export function Root<T extends string>({ value, onValueChange, ...props }: RootProps<T>) {
  return (
    <ToggleGroupContext value={{ value, onValueChange: onValueChange as Context["onValueChange"] }}>
      <div role="group" {...props} />
    </ToggleGroupContext>
  );
}

export function Item({ value, onClick, ...props }: ButtonProps & { value: string }) {
  const group = useContext(ToggleGroupContext);
  if (!group) throw new Error("ToggleGroup.Item musi być wewnątrz ToggleGroup.Root");
  return (
    <Button
      color="neutral"
      {...props}
      aria-pressed={group.value === value}
      onClick={(e) => {
        onClick?.(e);
        group.onValueChange(value);
      }}
    />
  );
}
