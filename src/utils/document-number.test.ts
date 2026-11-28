import { describe, expect, it } from "vitest";
import { generateDocumentNumber, validateDocumentNumberFormat } from "src/utils/document-number";

describe("validateDocumentNumberFormat", () => {
  it("rejects an empty or blank format", () => {
    expect(validateDocumentNumberFormat("").isValid).toBe(false);
    expect(validateDocumentNumberFormat("   ").isValid).toBe(false);
  });

  it("accepts {number} and {number:N} counters", () => {
    for (const format of [
      "PO-{number}",
      "PO-{number:4}",
      "{year}-{number}",
      "CMD-{year}-{month}-{number:3}",
    ]) {
      const result = validateDocumentNumberFormat(format);
      expect(result.isValid, format).toBe(true);
      expect(result.error).toBeUndefined();
    }
  });

  it("rejects an unknown variable and names it in the error", () => {
    const result = validateDocumentNumberFormat("ORD-{bogus}");
    expect(result.isValid).toBe(false);
    expect(result.error).toContain("{bogus}");
  });

  // F212: without a counter the same number is produced every time, so every
  // document after the first fails to find a free one.
  it("rejects a format with no counter", () => {
    for (const format of ["ORD-{year}", "ORD-{clientCode}", "ORD-{year}-{month}"]) {
      const result = validateDocumentNumberFormat(format);
      expect(result.isValid, format).toBe(false);
      expect(result.error).toContain("{number}");
    }
  });
});

describe("generateDocumentNumber", () => {
  const date = new Date(2026, 2, 5); // 2026-03-05 (month is 0-indexed)

  it("substitutes padded and plain counters", () => {
    expect(generateDocumentNumber("ORD-{number:3}", 7, date)).toBe("ORD-007");
    expect(generateDocumentNumber("{year}-{number}", 7, date)).toBe("2026-7");
  });
});
