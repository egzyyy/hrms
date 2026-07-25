import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("notifications.list", () => {
  it("gives admins a company-wide pending-leave notification", async () => {
    const n = await api.notifications.list("admin", "e1");
    expect(n.some((x) => /leave request/i.test(x.text) && x.unread)).toBe(true);
  });

  it("gives managers their own team's pending count", async () => {
    const n = await api.notifications.list("manager", "e2");
    expect(n.some((x) => /your team/i.test(x.text))).toBe(true);
  });

  it("tells an employee about a review to acknowledge", async () => {
    const n = await api.notifications.list("employee", "e3");
    expect(n.some((x) => /acknowledge/i.test(x.text) && x.unread)).toBe(true);
  });
});

describe("messages.list", () => {
  it("returns the inbox with unread items", async () => {
    const m = await api.messages.list("e3");
    expect(m.length).toBe(3);
    expect(m.filter((x) => x.unread).length).toBe(2);
  });
});
