import type { Metadata } from "next";
import "./globals.css";
import { SidebarNav } from "@/components/SidebarNav";

export const metadata: Metadata = {
  title: "myapp console",
  description: "Fleet operations console",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <div className="app-shell">
          <SidebarNav />
          <main className="app-main">{children}</main>
        </div>
      </body>
    </html>
  );
}
