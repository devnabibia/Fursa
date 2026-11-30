<script lang="ts">
  import { api, openCV } from "../api";
  export let role: string;
  export let signedOut: () => void;
  let current = "", next = "", delPw = "", msg = "", err = "", confirmText = "";
  const say = (m: string, e = "") => { msg = m; err = e; };
  async function change(e: Event) {
    e.preventDefault();
    try { await api.changePassword(current, next); current = next = ""; say("Password changed."); } catch (x: any) { say("", x.message); }
  }
  async function remove(e: Event) {
    e.preventDefault();
    try { await api.deleteAccount(delPw); signedOut(); } catch (x: any) { say("", x.message); }
  }
</script>

<details class="surface dash-panel account-panel">
  <summary>Account, privacy and your data</summary>
  <div class="account-grid">
    <form onsubmit={change}>
      <h3>Change password</h3>
      <label>Current password<input type="password" bind:value={current} autocomplete="current-password" required /></label>
      <label>New password (8+ characters)<input type="password" bind:value={next} minlength="8" autocomplete="new-password" required /></label>
      <button class="btn btn-outline btn-small">Change password</button>
    </form>
    {#if role !== "admin"}
      <div>
        <h3>Your data</h3>
        <p class="muted">Download a copy of what Fursa holds about you. Read the <a href="#privacy">Privacy Policy</a>.</p>
        <button class="btn btn-outline btn-small" onclick={() => openCV("/account/export", "fursa-my-data.json").catch((x) => say("", x.message))}>Download my data</button>
      </div>
      <form onsubmit={remove}>
        <h3>Delete my account</h3>
        <p class="muted">This permanently deletes your profile, CV, applications{role === "employer" ? ", and your vacancies" : ""}. It cannot be undone.</p>
        <label>Type DELETE to confirm<input bind:value={confirmText} autocomplete="off" /></label>
        <label>Your password<input type="password" bind:value={delPw} autocomplete="current-password" required /></label>
        <button class="btn btn-danger btn-small" disabled={confirmText !== "DELETE"}>Delete my account</button>
      </form>
    {/if}
  </div>
  {#if err}<p class="error" role="alert">{err}</p>{/if}{#if msg}<p class="muted" role="status">{msg}</p>{/if}
</details>
