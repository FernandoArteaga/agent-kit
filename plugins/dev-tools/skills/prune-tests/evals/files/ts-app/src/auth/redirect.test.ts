import { describe, it, expect } from "vitest";
import { safeRedirect } from "./redirect";

describe("safeRedirect", () => {
  it("falls back to / when empty", () => expect(safeRedirect(null)).toBe("/"));
  it("keeps relative paths", () => expect(safeRedirect("/settings")).toBe("/settings"));
  // regression: protocol-relative URLs bypassed the allowlist (#214)
  it("rejects protocol-relative URLs", () => expect(safeRedirect("//evil.com")).toBe("/"));
  it("allows allowlisted https hosts", () =>
    expect(safeRedirect("https://docs.example.com/x")).toBe("https://docs.example.com/x"));
  it("rejects other hosts", () => expect(safeRedirect("https://evil.com")).toBe("/"));
  it("rejects http on allowlisted hosts", () => expect(safeRedirect("http://app.example.com")).toBe("/"));
  it("rejects javascript: URLs", () => expect(safeRedirect("javascript:alert(1)")).toBe("/"));

  it("does not take too long", async () => {
    await new Promise((r) => setTimeout(r, 1500));
    expect(safeRedirect("/")).toBe("/");
  });
});
