<script lang="ts">
  // Open pull requests / issues from a search. kind="deps" adds Dependabot bulk actions.
  import Status from "./Status.svelte";
  import { ago, data, Fleet, load, matches, message, type Item } from "./data.svelte";

  let { kind }: { kind: "deps" | "prs" | "issues" } = $props();

  let query = $state("");
  let size = $state("");
  let selected = $state<Record<string, boolean>>({});
  let result = $state<Record<string, string>>({}); // per-row outcome of the last action
  let busy = $state(false);
  let commenting = $state("");
  let draft = $state("");

  $effect(() => { load(kind); });

  const key = (i: Item) => `${i.repo}#${i.number}`;
  // The backend re-checks all of this before merging; here it only drives "Select safe".
  const safe = (i: Item) =>
    (i.update === "patch" || i.update === "minor") && i.ci === "SUCCESS" && i.mergeable === "MERGEABLE" && !i.draft;

  const rows = $derived(
    (data[kind] ?? [])
      .filter((i) => !size || i.update === size)
      .filter((i) => matches(query, i.repo, i.title, i.author, ...(i.labels ?? []))),
  );
  const chosen = $derived(rows.filter((i) => selected[key(i)]));

  function selectSafe() {
    selected = Object.fromEntries(rows.filter(safe).map((i) => [key(i), true]));
  }

  // Runs one action per row, in order, so GitHub sees a steady trickle instead of a burst.
  async function each(items: Item[], action: (i: Item) => Promise<unknown>, done: string, drop = false) {
    busy = true;
    for (const i of items) {
      const k = key(i);
      result[k] = "…";
      try {
        await action(i);
        result[k] = done;
        selected[k] = false;
        if (drop) data[kind] = (data[kind] ?? []).filter((x) => key(x) !== k);
      } catch (e) {
        result[k] = message(e);
      }
    }
    busy = false;
  }

  const merge = () => each(chosen, (i) => Fleet.Merge(i.repo, i.number), "merged", true);
  const tell = (body: string) => each(chosen, (i) => Fleet.Comment(i.repo, i.number, body), "commented");

  async function close(i: Item) {
    if (confirm(`Close ${key(i)}?\n${i.title}`)) await each([i], (x) => Fleet.Close(x.repo, x.number), "closed", true);
  }

  async function comment(i: Item) {
    const body = draft.trim();
    if (!body) return;
    await each([i], (x) => Fleet.Comment(x.repo, x.number, body), "commented");
    commenting = draft = "";
  }
</script>

<div class="bar">
  <input type="search" placeholder="Filter by repo, title, author, label" bind:value={query} />
  {#if kind === "deps"}
    <select bind:value={size}>
      <option value="">Any update</option>
      <option value="patch">Patch</option>
      <option value="minor">Minor</option>
      <option value="major">Major</option>
      <option value="group">Group</option>
    </select>
    <button onclick={selectSafe} disabled={busy}>Select safe</button>
    <button class="primary" onclick={merge} disabled={busy || !chosen.length}>Merge {chosen.length || ""}</button>
    <button onclick={() => tell("@dependabot rebase")} disabled={busy || !chosen.length}>Rebase</button>
    <button onclick={() => tell("@dependabot recreate")} disabled={busy || !chosen.length}>Recreate</button>
  {/if}
  <span class="grow"></span>
  <span class="muted">{rows.length}</span>
  {#if data.synced[kind]}<span class="muted" title={data.synced[kind]?.toLocaleString()}>synced {ago(data.synced[kind])} ago</span>{/if}
  <button onclick={() => load(kind, true)} disabled={data.loading[kind] || busy}>
    {data.loading[kind] ? "Syncing…" : "Refresh"}
  </button>
</div>

{#if kind === "deps"}
  <p class="muted hint">
    Merge squashes only pull requests that are open, conflict-free and green, re-checked on GitHub at merge time.
    "Select safe" picks patch and minor updates; majors (and 0.x minors) need a look first.
  </p>
{/if}
{#if data.error[kind]}<p class="error">{data.error[kind]}</p>{/if}

<table>
  <thead>
    <tr>
      {#if kind === "deps"}<th></th>{/if}
      <th>Repository</th><th>Title</th>
      {#if kind === "deps"}<th>Update</th>{/if}
      {#if kind !== "issues"}<th>CI</th><th>Merge</th>{/if}
      <th class="num">Comments</th><th>Age</th><th></th>
    </tr>
  </thead>
  <tbody>
    {#each rows as i (key(i))}
      <tr>
        {#if kind === "deps"}<td><input type="checkbox" bind:checked={selected[key(i)]} /></td>{/if}
        <td class="repo">{i.repo}</td>
        <td>
          <a href={i.url}>#{i.number} {i.title}</a>
          {#if i.draft}<span class="muted">· draft</span>{/if}
          {#if kind !== "deps" && i.author}<span class="muted">· {i.author}</span>{/if}
          {#each i.labels ?? [] as l}<span class="label">{l}</span>{/each}
          {#if result[key(i)]}<div class={["muted", { error: !["…", "merged", "commented", "closed"].includes(result[key(i)]) }]}>{result[key(i)]}</div>{/if}
          {#if commenting === key(i)}
            <form class="bar" onsubmit={(e) => { e.preventDefault(); comment(i); }}>
              <input class="grow" placeholder="Comment" bind:value={draft} />
              <button disabled={busy}>Send</button>
              <button type="button" onclick={() => (commenting = "")}>Cancel</button>
            </form>
          {/if}
        </td>
        {#if kind === "deps"}<td><Status value={i.update} /></td>{/if}
        {#if kind !== "issues"}<td><Status value={i.ci} /></td><td><Status value={i.mergeable} /></td>{/if}
        <td class="num">{i.comments}</td>
        <td class="muted">{ago(i.createdAt)}</td>
        <td class="actions">
          <button onclick={() => { commenting = key(i); draft = ""; }} disabled={busy}>Comment</button>
          <button onclick={() => close(i)} disabled={busy}>Close</button>
        </td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  .repo { white-space: nowrap; }
  .hint { margin: -4px 0 12px; font-size: 12px; }
  .label { margin-left: 6px; padding: 0 6px; border: 1px solid var(--line); border-radius: 999px; font-size: 11px; color: var(--muted); }
  .actions { white-space: nowrap; }
  form { margin: 6px 0 0; }
</style>
