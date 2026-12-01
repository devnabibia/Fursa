import { resolveApiBase } from "./lib/apibase";
export type Role = "employer" | "seeker" | "admin";
export interface Seeker {
  id: string; name: string; phone: string; email: string; area: string; headline: string; education: string;
  years: number; experience: string; about: string; portfolio: string; expectedPay: number; available: boolean;
  skills: string[] | null; tech: string[] | null; languages: string[] | null; cvName: string;
}
export interface Interview { at: string; mode: string; location: string; notes: string; response: string }
export interface Vacancy {
  id: string; employer: string; title: string; description: string; area: string; skills: string[];
  type: string; pay: number; payPeriod: string; openings: number; hired: number; open: boolean;
  score: number; applied: boolean; applicants: number; expired?: boolean; closesAt?: string;
}
export interface Applicant { id: string; status: string; note: string; score: number; unlocked: boolean; interview: Interview | null; seeker: Seeker }
export interface Suggestion { id: string; name: string; area: string; skills: string[]; about: string; score: number; invited: boolean }
export interface MyApplication { id: string; status: string; vacancy: Vacancy; interview: Interview | null }
export interface Session { token: string; user: { id: string; name: string; phone: string; role: Role; unverified?: boolean }; seeker?: Seeker }
export type Stats = Record<string, number | undefined>;

export interface AdminVacancy { id: string; title: string; employer: string; area: string; open: boolean }
export interface AdminOverview {
  users: { id: string; name: string; phone: string; role: string; suspended: boolean; unverified?: boolean }[];
  vacancies: AdminVacancy[];
  reports: { id: string; reason: string; vacancy: AdminVacancy }[];
  messages: { id: string; name: string; contact: string; message: string; createdAt: string }[];
}

/** The request did not reach the Fursa API at all (wrong address, server down, no internet). */
export class ApiUnavailableError extends Error {}

const KEY = "Fursa.token";
const API_BASE = resolveApiBase((window as unknown as { FURSA_API_URL?: string }).FURSA_API_URL, import.meta.env.VITE_API_URL);
export const apiBase = API_BASE;
const apiUrl = (path: string) => `${API_BASE}/api${path}`;
export const getToken = () => localStorage.getItem(KEY);
export const setToken = (t: string | null) => (t ? localStorage.setItem(KEY, t) : localStorage.removeItem(KEY));

async function call<T>(path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {};
  const t = getToken();
  if (t) headers.Authorization = "Bearer " + t;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  let res: Response;
  try {
    res = await fetch(apiUrl(path), body === undefined ? { headers } : { method: "POST", headers, body: JSON.stringify(body) });
  } catch (e) {
    console.error("Fursa API unreachable:", apiUrl(path), e);
    throw new ApiUnavailableError("We could not reach the Fursa server. Check your connection and try again.");
  }
  const raw = await res.text();
  let data: any = {};
  if (raw) {
    try {
      data = JSON.parse(raw);
    } catch {
      // A web page or plain text came back instead of JSON: the request never reached the Fursa API.
      console.error(`Fursa API not found: ${res.status} from ${res.url}. Set FURSA_API_URL in config.js to the API address.`);
      throw new ApiUnavailableError("We could not reach the Fursa server right now. Please try again shortly.");
    }
  }
  if (!res.ok) throw new Error(data.error ?? `Request failed (HTTP ${res.status})`);
  return data as T;
}

export async function uploadCV(file: File): Promise<Seeker> {
  const fd = new FormData();
  fd.append("cv", file);
  const res = await fetch(apiUrl("/cv"), { method: "POST", headers: { Authorization: "Bearer " + getToken() }, body: fd });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error ?? "Upload failed");
  return data as Seeker;
}

export async function openCV(path: string, name: string) {
  const res = await fetch(apiUrl(path), { headers: { Authorization: "Bearer " + getToken() } });
  if (!res.ok) throw new Error((await res.json()).error ?? "Download failed");
  const url = URL.createObjectURL(await res.blob());
  const el = document.createElement("a");
  el.href = url; el.download = name || "cv"; el.click();
  URL.revokeObjectURL(url);
}

export const api = {
  register: (b: unknown) => call<Session>("/register", b),
  login: (phone: string, password: string) => call<Session>("/login", { phone, password }),
  me: () => call<Session>("/me"),
  stats: () => call<Stats>("/stats"),
  saveProfile: (p: Record<string, unknown>) => call<Seeker>("/profile", p),
  vacancies: (q = "", area = "") => call<Vacancy[]>(`/vacancies?q=${encodeURIComponent(q)}&area=${encodeURIComponent(area)}`),
  postVacancy: (v: Partial<Vacancy>) => call<Vacancy>("/vacancies", v),
  close: (id: string) => call<Vacancy>(`/vacancies/${id}/close`, {}),
  apply: (id: string, note: string) => call<unknown>(`/vacancies/${id}/apply`, { note }),
  myApplications: () => call<MyApplication[]>("/applications"),
  applicants: (id: string) => call<Applicant[]>(`/vacancies/${id}/applicants`),
  setStatus: (appId: string, status: string) => call<unknown>(`/applications/${appId}/status`, { status }),
  suggestions: (id: string) => call<Suggestion[]>(`/vacancies/${id}/suggestions`),
  invite: (id: string, seekerId: string) => call<unknown>(`/vacancies/${id}/invite`, { seekerId }),
  report: (id: string, reason: string) => call<unknown>(`/vacancies/${id}/report`, { reason }),
  adminOverview: () => call<AdminOverview>("/admin/overview"),
  adminRemove: (id: string) => call<unknown>(`/admin/vacancies/${id}/remove`, {}),
  adminDismiss: (id: string) => call<unknown>(`/admin/reports/${id}/dismiss`, {}),
  contact: (b: { name: string; contact: string; message: string; website: string }) => call<unknown>("/contact", b),
  adminDeleteMessage: (id: string) => call<unknown>(`/admin/messages/${id}/delete`, {}),
  interview: (appId: string, b: { at: string; mode: string; location: string; notes: string }) => call<unknown>(`/applications/${appId}/interview`, b),
  respond: (appId: string, accept: boolean) => call<unknown>(`/applications/${appId}/interview/respond`, { accept }),
  verifyPhone: (code: string) => call<Session>("/phone/verify", { code }),
  resendCode: () => call<{ ok: boolean }>("/phone/resend", {}),
  forgot: (phone: string) => call<{ ok: boolean; message: string }>("/password/forgot", { phone }),
  resetPassword: (phone: string, code: string, password: string) => call<{ ok: boolean }>("/password/reset", { phone, code, password }),
  changePassword: (current: string, password: string) => call<{ ok: boolean }>("/password/change", { current, password }),
  deleteAccount: (password: string) => call<{ ok: boolean }>("/account/delete", { password }),
  extend: (id: string, days: number) => call<{ ok: boolean }>(`/vacancies/${id}/extend`, { days }),
  adminTempPassword: (id: string) => call<{ password: string }>(`/admin/users/${id}/temp-password`, {}),
  adminSuspend: (id: string, suspended: boolean) => call<unknown>(`/admin/users/${id}/suspend`, { suspended }),
};
