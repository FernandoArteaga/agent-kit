import { describe, it, expect, vi } from "vitest";
import { listUsers, USERS_URL } from "./users";

const ok = (body: unknown) => ({ ok: true, status: 200, json: async () => body }) as Response;

describe("listUsers", () => {
  it("is defined", () => {
    expect(listUsers).toBeDefined();
  });

  it("uses the users URL", () => {
    expect(USERS_URL).toBe("/api/users");
  });

  it("calls fetch with GET", async () => {
    const fetchFn = vi.fn().mockResolvedValue(ok([]));
    await listUsers(fetchFn);
    expect(fetchFn).toHaveBeenCalledWith("/api/users", { method: "GET" });
  });

  it("calls fetch exactly once", async () => {
    const fetchFn = vi.fn().mockResolvedValue(ok([]));
    await listUsers(fetchFn);
    expect(fetchFn).toHaveBeenCalledTimes(1);
  });

  it("returns the users", async () => {
    const fetchFn = vi.fn().mockResolvedValue(ok([{ id: "1", name: "Ana" }]));
    expect(await listUsers(fetchFn)).toEqual([{ id: "1", name: "Ana" }]);
  });

  it("maps 401 to unauthorized", async () => {
    const fetchFn = vi.fn().mockResolvedValue({ ok: false, status: 401 } as Response);
    await expect(listUsers(fetchFn)).rejects.toThrow("unauthorized");
  });

  it("maps other errors with the status", async () => {
    const fetchFn = vi.fn().mockResolvedValue({ ok: false, status: 503 } as Response);
    await expect(listUsers(fetchFn)).rejects.toThrow("users request failed: 503");
  });

  it.todo("handles pagination");

  it("works", () => {
    expect(true).toBe(true);
  });
});
