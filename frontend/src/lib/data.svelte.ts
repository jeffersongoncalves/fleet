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

// A list older than this is synced again when its page opens.
const staleAfter = 5 * 60 * 1000;

// One list per page. On first visit the last sync comes from the local store at once,
// then the list syncs with GitHub in the background when stale; Refresh always syncs.
export const data = $state({
  repos: null as Repo[] | null,
  deps: null as Item[] | null,
  prs: null as Item[] | null,
  issues: null as Item[] | null,
  synced: {} as Partial<Record<Kind, Date | null>>,
  loading: {} as Partial<Record<Kind, boolean>>,
  error: {} as Partial<Record<Kind, string>>,
});

export async function load(kind: Kind, force = false) {
  if (data.loading[kind]) return;
  data.error[kind] = "";
  if (data[kind] === null) {
    try {
      const snap = await Fleet.Cached(kind);
      if (snap.syncedAt) {
        data[kind] = ((kind === "repos" ? snap.repos : snap.items) ?? []) as any; // Go nil slices arrive as null
        data.synced[kind] = new Date(snap.syncedAt);
      }
    } catch (e) {
      data.error[kind] = message(e);
    }
  }
  const synced = data.synced[kind];
  if (!force && synced && Date.now() - synced.getTime() < staleAfter) return;
  data.loading[kind] = true;
  try {
    data[kind] = ((await loaders[kind]()) ?? []) as any;
    data.synced[kind] = new Date();
    data.error[kind] = "";
  } catch (e) {
    data.error[kind] = message(e);
  } finally {
    data.loading[kind] = false;
  }
}

export function clear() {
  data.repos = data.deps = data.prs = data.issues = null;
  data.synced = {};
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
