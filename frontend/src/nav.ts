export interface NavItem { to: string; label: string; permission?: string }

export const NAV: NavItem[] = [
  { to: "/", label: "Dashboard" },
  { to: "/departments", label: "Departments", permission: "department:read" },
  { to: "/employees", label: "Employees", permission: "employee:read" },
  { to: "/teams", label: "Teams", permission: "team:read" },
  { to: "/invitations", label: "Invitations", permission: "invitation:manage" },
  { to: "/notifications", label: "Notifications", permission: "notification:read" },
  { to: "/intel", label: "INTEL", permission: "intel:read" },
  { to: "/flow", label: "FLOW", permission: "flow:read" },
  { to: "/guard", label: "GUARD", permission: "guard:read" },
  { to: "/nexus", label: "NEXUS", permission: "nexus:read" },
  { to: "/audit", label: "Audit logs", permission: "audit:read" },
];

/** UI convenience only: the server enforces every permission regardless of what the UI shows. */
export function visibleNav(perms: readonly string[]): NavItem[] {
  return NAV.filter((n) => !n.permission || perms.includes(n.permission));
}
