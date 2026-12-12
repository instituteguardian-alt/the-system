import type { NextAuthOptions } from "next-auth";
import CredentialsProvider from "next-auth/providers/credentials";

const roles = ["admin", "operator", "auditor", "ingest"] as const;
export type Role = (typeof roles)[number];

export type SessionUser = {
  id: string;
  tenantId: string;
  roles: Role[];
  accessToken: string;
};

declare module "next-auth" {
  interface Session {
    user: SessionUser;
  }
  interface User {
    id: string;
    tenantId: string;
    roles: Role[];
    accessToken: string;
  }
}

export const authOptions: NextAuthOptions = {
  session: { strategy: "jwt" },
  providers: [
    CredentialsProvider({
      name: "SSO",
      credentials: {
        token: { label: "Bearer", type: "password" },
      },
      async authorize(credentials) {
        if (!credentials?.token) return null;
        const res = await fetch(`${process.env.INGESTION_API_URL ?? ""}/v1/me`, {
          headers: { Authorization: `Bearer ${credentials.token}` },
        });
        if (!res.ok) return null;
        const body = (await res.json()) as {
          id: string;
          tenant_id: string;
          roles: Role[];
        };
        return {
          id: body.id,
          tenantId: body.tenant_id,
          roles: body.roles,
          accessToken: credentials.token,
        };
      },
    }),
  ],
  callbacks: {
    async jwt({ token, user }) {
      if (user) {
        token.uid = user.id;
        token.tenantId = user.tenantId;
        token.roles = user.roles;
        token.accessToken = user.accessToken;
      }
      return token;
    },
    async session({ session, token }) {
      session.user = {
        id: (token.uid as string) ?? "",
        tenantId: (token.tenantId as string) ?? "",
        roles: (token.roles as Role[]) ?? [],
        accessToken: (token.accessToken as string) ?? "",
      };
      return session;
    },
  },
  pages: { signIn: "/login" },
};
