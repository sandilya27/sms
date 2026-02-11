import type { components } from "./api-types";

export type Schemas = components["schemas"];

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
    /** Messages by field name, from the API's own validation. */
    readonly fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

export async function readError(res: Response) {
  const body: Partial<Schemas["ErrorModel"]> = await res.json().catch(() => ({}));
  const fields: Record<string, string> = {};
  for (const e of body.errors ?? []) {
    const name = e.location?.replace(/^body\./, "");
    if (name && e.message) fields[name] = e.message[0].toUpperCase() + e.message.slice(1) + ".";
  }
  const message = Object.keys(fields).length ? "Check the highlighted fields." : body.detail;
  return new ApiError(res.status, message ?? "The server could not be reached. Try again in a moment.", fields);
}

/** Calls the API from the browser. Server components use `read` in server.ts. */
export async function send<T = void>(method: "POST" | "PUT" | "PATCH" | "DELETE", path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch("/api/v1" + path, {
      method,
      headers: { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "You appear to be offline. Check your connection and try again.");
  }
  if (!res.ok) throw await readError(res);
  return res.status === 204 ? (undefined as T) : res.json();
}
