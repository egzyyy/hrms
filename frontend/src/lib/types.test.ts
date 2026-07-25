import { describe, it, expect } from "vitest";
import { statusVariant } from "./types";

describe("statusVariant", () => {
  it("maps Approved to success and Pending to warning", () => {
    expect(statusVariant("Approved")).toBe("success");
    expect(statusVariant("Pending")).toBe("warning");
    expect(statusVariant("Rejected")).toBe("danger");
    expect(statusVariant("On-leave")).toBe("info");
    expect(statusVariant("Inactive")).toBe("neutral");
  });
});
