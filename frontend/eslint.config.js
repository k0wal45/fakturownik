import js from "@eslint/js";
import reactHooks from "eslint-plugin-react-hooks";
import { defineConfig, globalIgnores } from "eslint/config";
import tseslint from "typescript-eslint";

const stylesLast = {
  selector: "ImportDeclaration[source.value=/\\.module\\.css$/] ~ ImportDeclaration",
  message: "Style importuj na końcu: wtedy klasa podana elementowi z src/ui wygrywa z jego własną.",
};

export default defineConfig([
  globalIgnores(["dist"]),
  {
    files: ["**/*.{ts,tsx}"],
    extends: [js.configs.recommended, tseslint.configs.recommendedTypeChecked, reactHooks.configs.flat.recommended],
    languageOptions: { parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname } },
    rules: {
      // const { id, ...reszta } = obiekt: pominięcie pola to nie nieużywana zmienna
      "@typescript-eslint/no-unused-vars": ["error", { ignoreRestSiblings: true }],
      "@typescript-eslint/no-misused-promises": ["error", { checksVoidReturn: { attributes: false } }],
    },
  },
  {
    files: ["src/ui/**/*.tsx"],
    rules: { "no-restricted-syntax": ["error", stylesLast] },
  },
  {
    files: ["src/App.tsx", "src/components/**/*.tsx", "src/pages/**/*.tsx"],
    rules: {
      "no-restricted-syntax": [
        "error",
        stylesLast,
        {
          selector: "JSXOpeningElement[name.name=/^(button|select|table|dialog|dl|h[1-6])$/]",
          message: "Użyj elementu z src/ui, żeby wygląd i dostępność były w jednym miejscu.",
        },
      ],
    },
  },
]);
