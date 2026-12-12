import type { Session } from "next-auth";
import { ApiClient } from "./api-client";

export function apiForSession(session: Session): ApiClient {
  const base = process.env.INGESTION_API_URL ?? process.env.NEXT_PUBLIC_INGESTION_API_URL ?? "http://127.0.0.1:8080";
  return new ApiClient(base, () => session.user.accessToken ?? null);
}
