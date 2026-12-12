import Link from "next/link";

const sections = [
  {
    title: "Command",
    links: [
      { href: "/", label: "Overview" },
      { href: "/planner", label: "Planner / Feedback" },
      { href: "/platforms", label: "Capability matrix" },
    ],
  },
  {
    title: "Fleet",
    links: [
      { href: "/endpoints", label: "Endpoints" },
      { href: "/delivery", label: "Delivery" },
      { href: "/exploitation", label: "Exploitation" },
      { href: "/implant", label: "Implant" },
      { href: "/c2", label: "C2" },
    ],
  },
  {
    title: "Policy & Ops",
    links: [
      { href: "/policies", label: "Policies" },
      { href: "/actions", label: "Actions" },
      { href: "/injection", label: "Injection" },
      { href: "/mesh", label: "Mesh" },
      { href: "/operations", label: "Operations" },
      { href: "/audit", label: "Audit" },
    ],
  },
];

export function SidebarNav() {
  return (
    <nav className="panel" style={{ borderRadius: 0, minHeight: "100vh", margin: 0 }}>
      <h2 style={{ marginTop: 0 }}>myapp</h2>
      {sections.map((s) => (
        <div key={s.title} style={{ marginBottom: 16 }}>
          <div className="muted" style={{ fontSize: 12, textTransform: "uppercase", letterSpacing: 1 }}>
            {s.title}
          </div>
          <ul style={{ listStyle: "none", padding: 0, margin: "6px 0 0 0" }}>
            {s.links.map((l) => (
              <li key={l.href} style={{ padding: "5px 0" }}>
                <Link href={l.href}>{l.label}</Link>
              </li>
            ))}
          </ul>
        </div>
      ))}
      <hr style={{ borderColor: "#232a38", margin: "16px 0" }} />
      <Link href="/api/auth/signout" className="muted">
        Sign out
      </Link>
    </nav>
  );
}
