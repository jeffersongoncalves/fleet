<script lang="ts">
  // A small coloured pill for CI states, mergeability and update sizes.
  let { value, title = "" }: { value: string; title?: string } = $props();

  const tone: Record<string, string> = {
    SUCCESS: "ok", FAILURE: "bad", ERROR: "bad", PENDING: "wait", EXPECTED: "wait",
    MERGEABLE: "ok", CONFLICTING: "bad", UNKNOWN: "muted",
    patch: "ok", minor: "warn", major: "bad", group: "muted", unknown: "muted",
  };
  const label: Record<string, string> = {
    SUCCESS: "passing", FAILURE: "failing", ERROR: "error", PENDING: "running", EXPECTED: "waiting",
    MERGEABLE: "clean", CONFLICTING: "conflict", UNKNOWN: "checking",
  };
</script>

<span class="pill {tone[value] ?? 'muted'}" {title}>{label[value] ?? (value || "no checks")}</span>

<style>
  .pill { display: inline-block; padding: 1px 8px; border-radius: 999px; font-size: 11px; font-weight: 600; white-space: nowrap; border: 1px solid transparent; }
  .ok { color: var(--ok); border-color: color-mix(in srgb, var(--ok) 45%, transparent); }
  .bad { color: var(--bad); border-color: color-mix(in srgb, var(--bad) 45%, transparent); }
  .warn { color: var(--warn); border-color: color-mix(in srgb, var(--warn) 45%, transparent); }
  .wait { color: var(--accent); border-color: color-mix(in srgb, var(--accent) 45%, transparent); }
  .muted { color: var(--muted); border-color: var(--line); }
</style>
