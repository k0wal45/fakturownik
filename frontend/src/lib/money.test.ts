import { expect, test } from "vitest";
import { formatAmount, formatNumber, formatRate, formatWhole } from "./money";

test("jeden zapis kwot, niezależnie od języka", () => {
  expect(formatNumber("1920.00")).toMatch(/^1\s920,00$/);
  expect(formatAmount("1234567.5", "EUR")).toMatch(/^1\s234\s567,50\sEUR$/);
  expect(formatWhole("8220")).toMatch(/^8\s220$/);
  expect(formatRate("4.2815")).toBe("4,2815");
  expect(formatRate("0.170001")).toBe("0,170001");
});
