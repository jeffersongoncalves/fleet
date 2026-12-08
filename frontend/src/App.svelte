<script lang="ts">
  import type { Session } from "../bindings/github.com/jeffersongoncalves/fleet";
  import Items from "./lib/Items.svelte";
  import Login from "./lib/Login.svelte";
  import Repos from "./lib/Repos.svelte";
  import { data, Fleet, message } from "./lib/data.svelte";

  const pages = {
    deps: "Dependabot",
    ci: "CI",
    prs: "Pull requests",
    issues: "Issues",
    repos: "Repositories",
  } as const;
  type Page = keyof typeof pages;

  let session = $state<Session | null>(null);
  let error = $state("");
  let page = $state<Page>("deps");

  Fleet.Session().then((s) => (session = s)).catch((e) => (error = message(e)));

  const count = (p: Page) =>
    p === "ci" ? data.repos?.filter((r) => !r.archived && !r.fork && (r.ci === "FAILURE" || r.ci === "ERROR")).length
    : p === "repos" ? data.repos?.length
    : data[p]?.length;

  async function logout() {
    await Fleet.Logout();
    session = await Fleet.Session();
    data.repos = data.deps = data.prs = data.issues = null;
  }
</script>

{#if error}
  <p class="error">{error}</p>
{:else if !session}
  <p class="muted center">Loading…</p>
{:else if !session.loggedIn}
  <Login {session} onlogin={(s) => (session = s)} />
{:else}
  <div class="shell">
    <nav>
      <div class="brand">Fleet</div>
      {#each Object.entries(pages) as [id, label]}
        <button class:active={page === id} onclick={() => (page = id as Page)}>
          {label}
          {#if count(id as Page) != null}<span class="count">{count(id as Page)}</span>{/if}
        </button>
      {/each}
      <div class="grow"></div>
      <div class="muted who">{session.login}</div>
      <button onclick={logout}>Sign out</button>
    </nav>
    <main>
      {#if page === "repos"}<Repos />
      {:else if page === "ci"}<Repos ci />
      {:else}{#key page}<Items kind={page} />{/key}
      {/if}
    </main>
  </div>
{/if}

<style>
  .shell { display: grid; grid-template-columns: 190px 1fr; height: 100vh; }
  nav { display: flex; flex-direction: column; gap: 2px; padding: 12px 8px; border-right: 1px solid var(--line); background: var(--panel); }
  nav button { border: 0; background: none; text-align: left; display: flex; justify-content: space-between; }
  nav button.active { background: var(--bg); color: var(--accent); }
  .brand { font-size: 18px; font-weight: 700; padding: 4px 10px 12px; }
  .grow { flex: 1; }
  .who { padding: 0 10px 4px; }
  .count { color: var(--muted); font-size: 11px; }
  main { overflow: auto; padding: 16px 20px; }
  .center { text-align: center; margin-top: 30vh; }
</style>
