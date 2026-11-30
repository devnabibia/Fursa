<script lang="ts">
  import { api } from "../api";
  import type { Session } from "../api";
  export let phone: string;
  export let onverified: (s: Session) => void;
  let code = "", msg = "", err = "", busy = false;
  async function verify(e: Event) {
    e.preventDefault(); err = ""; msg = ""; busy = true;
    try { onverified(await api.verifyPhone(code.trim())); } catch (x: any) { err = x.message; } finally { busy = false; }
  }
  async function resend() {
    err = ""; msg = "";
    try { await api.resendCode(); msg = "We sent a new code."; } catch (x: any) { err = x.message; }
  }
</script>

<section class="surface dash-panel verify-box" role="region" aria-label="Verify your phone number">
  <span class="eyebrow">ONE QUICK STEP</span>
  <h2>Verify your phone number</h2>
  <p class="muted">We sent a 6-digit code by SMS to <b>{phone}</b>. Enter it to start applying, posting and contacting people.</p>
  <form class="verify-form" onsubmit={verify}>
    <label>6-digit code<input bind:value={code} inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="123456" required /></label>
    <button class="btn btn-primary" disabled={busy || code.trim().length !== 6}>{busy ? "Checking…" : "Verify"}</button>
    <button class="btn btn-outline" type="button" onclick={resend}>Send a new code</button>
  </form>
  {#if err}<p class="error" role="alert">{err}</p>{/if}{#if msg}<p class="muted" role="status">{msg}</p>{/if}
</section>
