<script lang="ts">
  // Catalog of every repository; with ci=true it becomes the CI panel (failing first).
  import Status from "./Status.svelte";
  import { ago, data, load, matches } from "./data.svelte";

  let { ci = false }: { ci?: boolean } = $props();

  let query = $state("");
  let owner = $state("");
  let archived = $state(false);
  let forks = $state(false);
  // svelte-ignore state_referenced_locally
  let cistate = $state(ci ? "failing" : ""); // initial filter only; the user can change it

  $effect(() => { load("repos"); });

  const failing = (s: string) => s === "FAILURE" || s === "ERROR";
  const owners = $derived([...new Set((data.repos ?? []).map((r) => r.owner))].sort());
  const rows = $derived(
    (data.repos ?? [])
      .filter((r) => (archived || !r.archived) && (forks || !r.fork))
      .filter((r) => !owner || r.owner === owner)
      .filter((r) => !cistate || (cistate === "failing" ? failing(r.ci) : cistate === "none" ? !r.ci : r.ci === cistate))
      .filter((r) => matches(query, r.fullName, r.description, r.language))
      .sort((a, b) => (ci ? Number(failing(b.ci)) - Number(failing(a.ci)) : 0)),
  );
</script>

<div class="bar">
  <input type="search" placeholder="Filter repositories" bind:value={query} />
  <select bind:value={owner}>
    <option value="">All owners</option>
    {#each owners as o}<option>{o}</option>{/each}
  </select>
  <select bind:value={cistate}>
    <option value="">Any CI</option>
    <option value="failing">Failing</option>
    <option value="SUCCESS">Passing</option>
    <option value="PENDING">Running</option>
    <option value="none">No checks</option>
  </select>
  <label><input type="checkbox" bind:checked={archived} /> archived</label>
  <label><input type="checkbox" bind:checked={forks} /> forks</label>
  <span class="grow"></span>
  <span class="muted">{rows.length} of {data.repos?.length ?? 0}</span>
  {#if data.synced.repos}<span class="muted" title={data.synced.repos.toLocaleString()}>synced {ago(data.synced.repos)} ago</span>{/if}
  <button onclick={() => load("repos", true)} disabled={data.loading.repos}>
    {data.loading.repos ? "Syncing…" : "Refresh"}
  </button>
</div>

{#if data.error.repos}<p class="error">{data.error.repos}</p>{/if}

<table>
  <thead>
    <tr>
      <th>Repository</th><th>CI</th><th>Release</th><th class="num">Stars</th>
      <th class="num">Issues</th><th class="num">PRs</th><th>Pushed</th>
    </tr>
  </thead>
  <tbody>
    {#each rows as r (r.fullName)}
      <tr>
        <td>
          <a href={r.url}>{r.fullName}</a>
          {#if r.private}<span class="muted">· private</span>{/if}
          {#if r.archived}<span class="muted">· archived</span>{/if}
          <div class="muted desc">{r.description}</div>
        </td>
        <td>
          <a href={`${r.url}/actions?query=branch%3A${encodeURIComponent(r.defaultBranch)}`}>
            <Status value={r.ci} />
          </a>
        </td>
        <td>{r.release}</td>
        <td class="num">{r.stars}</td>
        <td class="num"><a href={`${r.url}/issues`}>{r.openIssues}</a></td>
        <td class="num"><a href={`${r.url}/pulls`}>{r.openPRs}</a></td>
        <td class="muted">{ago(r.pushedAt)}</td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  .desc { font-size: 12px; max-width: 640px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  label { display: flex; gap: 4px; align-items: center; }
</style>
