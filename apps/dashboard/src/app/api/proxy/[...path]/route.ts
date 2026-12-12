import { NextRequest, NextResponse } from "next/server";
import { getServerSession } from "next-auth";
import { authOptions } from "@/lib/auth";

const FORWARD_REQ_HEADERS = [
  "content-type",
  "accept",
  "idempotency-key",
  "x-request-id",
  "if-match",
  "if-none-match",
];

const FORWARD_RES_HEADERS = [
  "content-type",
  "etag",
  "x-request-id",
  "x-ratelimit-remaining",
  "retry-after",
];

async function forward(req: NextRequest, path: string[]) {
  const session = await getServerSession(authOptions);
  if (!session?.user?.accessToken) {
    return NextResponse.json({ error: "unauthenticated" }, { status: 401 });
  }

  const base =
    process.env.INGESTION_API_URL ??
    process.env.NEXT_PUBLIC_INGESTION_API_URL ??
    "http://127.0.0.1:8080";

  // Preserve query string
  const search = req.nextUrl.search; // includes leading ?
  const target = `${base.replace(/\/$/, "")}/${path.join("/")}${search}`;

  const headers: Record<string, string> = {
    Authorization: `Bearer ${session.user.accessToken}`,
  };
  for (const h of FORWARD_REQ_HEADERS) {
    const v = req.headers.get(h);
    if (v) headers[h] = v;
  }
  if (!headers["content-type"] && req.method !== "GET" && req.method !== "HEAD") {
    headers["content-type"] = "application/json";
  }

  const init: RequestInit = {
    method: req.method,
    headers,
  };
  if (req.method !== "GET" && req.method !== "HEAD") {
    init.body = await req.text();
  }

  let res: Response;
  try {
    res = await fetch(target, init);
  } catch (err) {
    return NextResponse.json(
      { error: "upstream_unreachable", detail: String(err) },
      { status: 502 }
    );
  }

  const body = await res.text();
  const outHeaders = new Headers();
  for (const h of FORWARD_RES_HEADERS) {
    const v = res.headers.get(h);
    if (v) outHeaders.set(h, v);
  }
  if (!outHeaders.has("content-type")) {
    outHeaders.set("content-type", "application/json");
  }

  return new NextResponse(body, {
    status: res.status,
    headers: outHeaders,
  });
}

export async function GET(req: NextRequest, ctx: { params: { path: string[] } }) {
  return forward(req, ctx.params.path);
}
export async function POST(req: NextRequest, ctx: { params: { path: string[] } }) {
  return forward(req, ctx.params.path);
}
export async function PATCH(req: NextRequest, ctx: { params: { path: string[] } }) {
  return forward(req, ctx.params.path);
}
export async function PUT(req: NextRequest, ctx: { params: { path: string[] } }) {
  return forward(req, ctx.params.path);
}
export async function DELETE(req: NextRequest, ctx: { params: { path: string[] } }) {
  return forward(req, ctx.params.path);
}
