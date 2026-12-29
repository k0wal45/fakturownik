import { expect, test } from "vitest";

const modules = import.meta.glob<string>("/src/**/*.module.css", { eager: true, query: "?raw", import: "default" });
const sources = import.meta.glob<string>("/src/**/*.tsx", { eager: true, query: "?raw", import: "default" });

const folder = (path: string) => path.slice(0, path.lastIndexOf("/") + 1);
const names = (text: string, pattern: RegExp) => [...text.matchAll(pattern)].map((match) => match[1]);
const unique = (list: string[]) => [...new Set(list)].sort();

/** Literówka w `styles.nazwa` nie jest błędem dla TypeScriptu: element po prostu nie ma wtedy klasy. */
test.each(Object.keys(modules))("%s: klasy w stylach i w komponencie są te same", (path) => {
  const users = Object.keys(sources).filter(
    (file) => folder(file) === folder(path) && sources[file].includes(`from "./${path.slice(folder(path).length)}"`),
  );
  const used = users.flatMap((file) => names(sources[file], /\bstyles\.(\w+)/g));
  const defined = names(modules[path].replace(/\/\*[^]*?\*\//g, ""), /\.([a-z]\w*)/gi);
  expect(defined).not.toEqual([]);
  expect(unique(used)).toEqual(unique(defined));
});
