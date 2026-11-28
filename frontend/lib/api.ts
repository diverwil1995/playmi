import type { components } from "./api.gen";
import { isMessageKey, t } from "./i18n";

// Calls the HTTP API described in backend/api/openapi.yaml; the types come from it through api.gen.ts.

type ApiError = components["schemas"]["Error"]["error"];

/** ApiFailure carries a message that can be shown as is. */
export class ApiFailure extends Error {}

async function call(path: string, body?: unknown): Promise<Response> {
  let res: Response;
  try {
    res = await fetch(path, {
      method: "POST",
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiFailure(t("error.network"));
  }
  if (res.ok) return res;
  let code: ApiError | undefined;
  try {
    code = ((await res.json()) as components["schemas"]["Error"]).error;
  } catch {
    // Not one of our error bodies, for example a proxy error page.
  }
  const key = `error.${code}`;
  throw new ApiFailure(isMessageKey(key) ? t(key) : t("error.network"));
}

/** createRoom opens a room and returns its code. */
export async function createRoom(): Promise<string> {
  const res = await call("/rooms");
  return ((await res.json()) as components["schemas"]["Room"]).code;
}

/** joinRoom joins as name with an avatar; the server answers with the cookie that identifies this phone from now on. */
export async function joinRoom(code: string, name: string, avatar: string): Promise<void> {
  const body: components["schemas"]["JoinRequest"] = { name, avatar };
  await call(`/rooms/${encodeURIComponent(code)}/players`, body);
}
