import { describe, expect, it } from "vitest";
import { visibleNav } from "./nav";

describe("visibleNav", () => {
  it("shows only the dashboard with no permissions", () => {
    expect(visibleNav([]).map((n) => n.label)).toEqual(["Dashboard"]);
  });
  it("hides audit logs from members", () => {
    const labels = visibleNav(["department:read", "employee:read"]).map((n) => n.label);
    expect(labels).toContain("Departments");
    expect(labels).not.toContain("Audit logs");
  });
  it("shows everything to an admin", () => {
    expect(visibleNav(["department:read", "employee:read", "audit:read"])).toHaveLength(4);
  });
});
