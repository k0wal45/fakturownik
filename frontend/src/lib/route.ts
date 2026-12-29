import { useSyncExternalStore } from "react";

function subscribe(onChange: () => void) {
  window.addEventListener("hashchange", onChange);
  return () => window.removeEventListener("hashchange", onChange);
}

/** Prosty routing po adresie: "#/invoices/12" → "invoices/12". Bez adresu otwiera się lista faktur. */
export function currentPlace(): string {
  return location.hash.replace(/^#/, "").split("/").filter(Boolean).join("/") || "invoices";
}

export function usePlace(): string {
  return useSyncExternalStore(subscribe, currentPlace);
}

export function navigate(path: string) {
  location.hash = `#/${path}`;
}
