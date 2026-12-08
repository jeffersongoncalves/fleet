import { Browser } from "@wailsio/runtime";
import { Fleet } from "../../bindings/github.com/jeffersongoncalves/fleet";
import type { Item, Repo } from "../../bindings/github.com/jeffersongoncalves/fleet/internal/github/models";

export type { Item, Repo };
export { Fleet };

type Kind = "repos" | "deps" | "prs" | "issues";

const loaders: Record<Kind, () => Promise<any[] | null>> = {
  repos: Fleet.Repos,
  deps: Fleet.DependabotPRs,
  prs: Fleet.PullRequests,
  issues: Fleet.Issues,
};

// One list per page, loaded on first visit and on Refresh; the backend keeps no cache.
export const data = $state({
  repos: null as Repo[] | null,
  deps: null as Item[] | null,
  prs: null as Item[] | null,
  issues: null as Item[] | null,
  loading: {} as Partial<Record<Kind, boolean>>,
  error: {} as Partial<Record<Kind, string>>,
});

export async function load(kind: Kind, force = false) {
  if (data.loading[kind] || (data[kind] && !force)) return;
  data.loading[kind] = true;
  data.error[kind] = "";
  try {
    data[kind] = ((await loaders[kind]()) ?? []) as any; // Go nil slices arrive as null
  } catch (e) {
    data.error[kind] = message(e);
  } finally {
    data.loading[kind] = false;
  }
}

export function message(e: unknown): string {
  if (e && typeof e === "object" && "message" in e) return String((e as any).message);
  return String(e);
}

export const open = (url: string) => Browser.OpenURL(url);

export function ago(date: string | Date | null | undefined): string {
  if (!date) return "";
  const s = (Date.now() - new Date(date).getTime()) / 1000;
  if (s < 3600) return `${Math.max(1, Math.round(s / 60))}m`;
  if (s < 86400) return `${Math.round(s / 3600)}h`;
  if (s < 86400 * 60) return `${Math.round(s / 86400)}d`;
  if (s < 86400 * 730) return `${Math.round(s / (86400 * 30))}mo`;
  return `${Math.round(s / (86400 * 365))}y`;
}

/** Case-insensitive match of every whitespace-separated word against the given fields. */
export function matches(query: string, ...fields: (string | undefined | null)[]): boolean {
  const hay = fields.join(" ").toLowerCase();
  return query.toLowerCase().split(/\s+/).filter(Boolean).every((w) => hay.includes(w));
}
