<script lang="ts">
  import type { Session } from "../../bindings/github.com/jeffersongoncalves/fleet";
  import type { DeviceCode } from "../../bindings/github.com/jeffersongoncalves/fleet/internal/auth/models";
  import { Fleet, message, open } from "./data.svelte";

  let { session, onlogin }: { session: Session; onlogin: (s: Session) => void } = $props();

  let code = $state<DeviceCode | null>(null);
  let error = $state("");
  let pending: { cancel(): void } | null = null;

  async function start() {
    error = "";
    try {
      code = await Fleet.StartLogin();
      open(code.verification_uri);
      const wait = Fleet.FinishLogin();
      pending = wait;
      onlogin(await wait);
    } catch (e) {
      if (!cancelled) error = message(e);
      code = null;
      cancelled = false;
    } finally {
      pending = null;
    }
  }

  let cancelled = false;
  function cancel() {
    cancelled = true;
    pending?.cancel();
    code = null;
  }
</script>

<div class="login">
  <h1>Fleet</h1>
  <p class="muted">Dependabot PRs, CI, issues and pull requests across all your repositories.</p>

  {#if !session.clientConfigured}
    <p class="error">
      No GitHub OAuth client ID is built in. Set <code>FLEET_GITHUB_CLIENT_ID</code>, or
      <code>FLEET_GITHUB_TOKEN</code> to use a personal access token, and restart.
    </p>
  {:else if code}
    <p>Enter this code on GitHub:</p>
    <div class="code">{code.user_code}</div>
    <p class="muted">
      Opened <a href={code!.verification_uri}>{code.verification_uri}</a>. Waiting for approval…
    </p>
    <button onclick={() => navigator.clipboard.writeText(code!.user_code)}>Copy code</button>
    <button onclick={cancel}>Cancel</button>
  {:else}
    <button class="primary" onclick={start}>Sign in with GitHub</button>
  {/if}

  {#if error}<p class="error">{error}</p>{/if}
</div>

<style>
  .login { max-width: 420px; margin: 18vh auto 0; text-align: center; }
  h1 { font-size: 28px; margin: 0 0 4px; }
  .code { font: 600 28px/1 ui-monospace, monospace; letter-spacing: 4px; margin: 12px 0; }
  button { margin: 4px; }
</style>
