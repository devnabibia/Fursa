<script lang="ts">
  import { api } from "../api";
  export let phone = "";
  export let onback: () => void;
  let step: "ask" | "code" | "done" = "ask";
  let code = "", password = "", msg = "", err = "", busy = false;
  async function ask(e: Event) {
    e.preventDefault(); err = ""; busy = true;
    try { const r = await api.forgot(phone.trim()); msg = r.message; if (r.ok) step = "code"; else err = r.message; }
    catch (x: any) { err = x.message; } finally { busy = false; }
  }
  async function reset(e: Event) {
    e.preventDefault(); err = ""; busy = true;
    try { await api.resetPassword(phone.trim(), code.trim(), password); step = "done"; }
    catch (x: any) { err = x.message; } finally { busy = false; }
  }
</script>

{#if step === "ask"}
  <form onsubmit={ask}>
    <h3>Reset your password</h3>
    <p class="muted">Enter your phone number and we will text you a 6-digit code.</p>
    <label>Phone number<input bind:value={phone} placeholder="07…" autocomplete="tel" required /></label>
    {#if err}<p class="error" role="alert">{err}</p>{/if}
    <button class="btn btn-primary btn-full" disabled={busy}>{busy ? "Sending…" : "Send me a code"}</button>
    <button type="button" class="link-btn" onclick={onback}>Back to sign in</button>
  </form>
{:else if step === "code"}
  <form onsubmit={reset}>
    <h3>Enter your code</h3>
    <p class="muted" role="status">{msg}</p>
    <label>6-digit code<input bind:value={code} inputmode="numeric" autocomplete="one-time-code" maxlength="6" required /></label>
    <label>New password<input type="password" bind:value={password} minlength="8" autocomplete="new-password" required /></label>
    {#if err}<p class="error" role="alert">{err}</p>{/if}
    <button class="btn btn-primary btn-full" disabled={busy}>{busy ? "Saving…" : "Set new password"}</button>
    <button type="button" class="link-btn" onclick={() => (step = "ask")}>Send a new code</button>
  </form>
{:else}
  <div role="status">
    <h3>Password changed</h3>
    <p class="muted">You can now sign in with your new password.</p>
    <button class="btn btn-primary btn-full" onclick={onback}>Go to sign in</button>
  </div>
{/if}
