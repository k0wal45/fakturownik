import { useCallback, useEffect, useState } from "react";

/**
 * Pobiera dane i pomija odpowiedzi, które przyszły po zmianie zapytania.
 * Funkcja load musi być stała między renderami (metoda api albo useCallback).
 */
export function useLoad<T>(load: () => Promise<T>, onError: (e: unknown) => void) {
  const [data, setData] = useState<T>();
  const [version, setVersion] = useState(0);
  useEffect(() => {
    let current = true;
    load().then(
      (d) => {
        if (current) setData(d);
      },
      (e: unknown) => {
        if (current) onError(e);
      },
    );
    return () => {
      current = false;
    };
  }, [load, version, onError]);
  const reload = useCallback(() => setVersion((v) => v + 1), []);
  return { data, setData, reload };
}
