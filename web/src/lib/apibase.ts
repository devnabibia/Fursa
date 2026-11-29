// Works out where the Go API lives.
// Empty means "same website address" (the Go server hosts the site and the API together).
// Accepts https://api.example.com, https://api.example.com/ or https://api.example.com/api and always returns
// the address without a trailing slash or a trailing /api, so requests never become /api/api/...
export function resolveApiBase(runtime?: unknown, build?: unknown): string {
  for (const raw of [runtime, build]) {
    if (typeof raw !== "string") continue;
    const v = raw.trim().replace(/\/+$/, "").replace(/\/api$/i, "").replace(/\/+$/, "");
    if (v) return v;
  }
  return "";
}
