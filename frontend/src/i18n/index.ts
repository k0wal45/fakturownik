import { createContext, useContext } from "react";
import { en } from "./en";
import { pl } from "./pl";

export type Lang = "pl" | "en";
export type MessageKey = keyof typeof pl;
export type Messages = Record<MessageKey, string>;
export type Translate = (key: MessageKey, params?: Record<string, string | number>) => string;

const messages: Record<Lang, Messages> = { pl, en };
const STORAGE_KEY = "lang";

export function initialLang(): Lang {
  return localStorage.getItem(STORAGE_KEY) === "en" ? "en" : "pl";
}

export function storeLang(lang: Lang) {
  localStorage.setItem(STORAGE_KEY, lang);
}

export function translate(lang: Lang, key: MessageKey, params: Record<string, string | number> = {}): string {
  return messages[lang][key].replace(/\{(\w+)\}/g, (whole, name: string) => String(params[name] ?? whole));
}

export const LangContext = createContext<Lang>("pl");

export function useLang(): Lang {
  return useContext(LangContext);
}

export function useT(): Translate {
  const lang = useLang();
  return (key, params) => translate(lang, key, params);
}
