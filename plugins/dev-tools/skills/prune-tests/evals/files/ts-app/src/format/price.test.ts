import { describe, it, expect } from "vitest";
import { formatPrice } from "./price";

describe("formatPrice", () => {
  it("formats 100 cents", () => expect(formatPrice(100)).toBe("$1.00"));
  it("formats 250 cents", () => expect(formatPrice(250)).toBe("$2.50"));
  it("formats 999 cents", () => expect(formatPrice(999)).toBe("$9.99"));
  it("formats 1234 cents", () => expect(formatPrice(1234)).toBe("$12.34"));
  it("formats 5 cents", () => expect(formatPrice(5)).toBe("$0.05"));
  it("formats negatives", () => expect(formatPrice(-250)).toBe("-$2.50"));
  it("formats thousands with separators", () => expect(formatPrice(123456)).toBe("$1,234.56"));
  it("formats millions compactly", () => expect(formatPrice(250_000_000)).toBe("$2.5M"));
  it("rejects fractional cents", () => expect(() => formatPrice(1.5)).toThrow(RangeError));
});
