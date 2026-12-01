<script lang="ts">
  import { onMount } from "svelte";
  import { api, apiBase, getToken, setToken, uploadCV, openCV, ApiUnavailableError } from "./api";
  import { SITE } from "./site";
  import Legal from "./lib/Legal.svelte";
  import PhoneVerify from "./lib/PhoneVerify.svelte";
  import ForgotPassword from "./lib/ForgotPassword.svelte";
  import AccountPanel from "./lib/AccountPanel.svelte";
  import type { Session, Stats, Vacancy, Seeker, MyApplication, Applicant, Suggestion, AdminOverview } from "./api";

  let page = location.hash.slice(1);
  let session: Session | null = null;
  let ready = false;
  let stats: Stats = {};
  let authMode: "login" | "register" = "login";
  let auth = { name: "", phone: "", password: "", role: "seeker", area: "Nairobi", skills: "", consent: false };
  let showForgot = false;
  let error = "";
  let message = "";
  let cf = { name: "", contact: "", message: "", website: "" };
  let health = "checking", storage = "", saveError = "", sms = false;
  async function checkHealth() {
    health = "checking";
    try {
      const r = await fetch(`${apiBase}/api/health`);
      const j = await r.json().catch(() => null);
      health = j && j.app === "fursa" ? "ok" : `notfound:${r.status}`;
      storage = j?.storage ?? ""; saveError = j?.saveError ?? ""; sms = !!j?.sms;
    } catch { health = "unreachable"; }
  }
  $: if (page === "status") checkHealth();
  let cSending = false, cDone = false, cError = "", cUnavailable = false;
  let cField: Record<string, string> = {};
  let tab = "find";
  let vacancies: Vacancy[] = [];
  let applications: MyApplication[] = [];
  let query = "";
  let area = "";
  let selected: Record<string, string> = {};
  let coverNote: Record<string, string> = {};
  let profile: Record<string, any> = {};
  let overview: AdminOverview | null = null;
  let post = { title: "", description: "", area: "Nairobi", skills: "", type: "contract", pay: 20000, payPeriod: "month", openings: 1, closesOn: defaultClose() };
  let panel: Record<string, string> = {};
  let applicants: Record<string, Applicant[]> = {};
  let suggestions: Record<string, Suggestion[]> = {};
  let interview: Record<string, { at: string; mode: string; location: string; notes: string }> = {};

  const list = (s: string) => s.split(",").map(x => x.trim()).filter(Boolean);
  function defaultClose() { return new Date(Date.now() + 30 * 864e5).toISOString().slice(0, 10); }
  const today = () => new Date().toISOString().slice(0, 10);
  const shortDate = (s: string) => new Date(s).toLocaleDateString("en-KE", { day: "numeric", month: "short", year: "numeric" });
  async function tempPw(u: { id: string; name: string }) {
    try { const r = await api.adminTempPassword(u.id); message = `Temporary password for ${u.name}: ${r.password} (shown once; ask them to change it under Account).`; error = ""; }
    catch (e: any) { error = e.message; }
  }
  const pay = (v: Vacancy) => `KES ${Number(v.pay || 0).toLocaleString("en-KE")}/${v.payPeriod}`;
  const fmt = (s: string) => new Date(s).toLocaleString("en-KE", { dateStyle: "medium", timeStyle: "short" });
  const go = (hash = "") => { location.hash = hash; page = hash; window.scrollTo(0,0); };
  async function loadStats() { try { stats = await api.stats(); } catch {} }
  async function loadJobs() { try { vacancies = await api.vacancies(query, area); } catch (e:any) { error = e.message; } }
  async function loadApplications() { try { applications = await api.myApplications(); } catch (e:any) { error = e.message; } }
  async function refresh() {
    try { session = await api.me(); } catch {}
    await loadStats();
  }
  async function signIn() {
    if (authMode === "register" && !auth.consent) { error = "Please accept the Privacy Policy and Terms to create an account."; return; }
    error = "";
    try {
      const s = authMode === "login" ? await api.login(auth.phone, auth.password) : await api.register({ ...auth, skills: list(auth.skills) });
      setToken(s.token); session = s; await loadStats(); await loadJobs(); tab = s.user.role === "seeker" ? "find" : "mine";
    } catch (e:any) { error = e.message; }
  }
  function signOut() { setToken(null); session = null; stats = {}; go(""); }
  async function saveProfile() {
    try {
      const payload = { ...profile, skills: list(profile.skills || ""), tech: list(profile.tech || ""), languages: list(profile.languages || "") };
      await api.saveProfile(payload);
      message = "Your profile has been saved.";
      await refresh();
    } catch (e:any) { error = e.message; }
  }
  async function apply(v: Vacancy) {
    try { await api.apply(v.id, coverNote[v.id] || ""); message = "Application sent."; await loadJobs(); await loadApplications(); selected[v.id] = ""; }
    catch (e:any) { error = e.message; }
  }
  async function loadPanel(v: Vacancy, mode: string) {
    panel[v.id] = panel[v.id] === mode ? "" : mode;
    try {
      if (mode === "applicants") applicants[v.id] = await api.applicants(v.id);
      else suggestions[v.id] = await api.suggestions(v.id);
    } catch (e:any) { error = e.message; }
  }
  async function act(p: Promise<unknown>) {
    try { await p; error = ""; await loadJobs(); for (const id of Object.keys(panel)) if (panel[id] === "applicants") { const a = vacancies.find(v => v.id === id); if (a) applicants[id] = await api.applicants(id); } }
    catch (e:any) { error = e.message; }
  }
  async function loadAdmin() { try { overview = await api.adminOverview(); } catch (e:any) { error = e.message; } }
  async function postJob() {
    try { await api.postVacancy({ ...post, skills: list(post.skills) }); post = { title:"", description:"", area:"Nairobi", skills:"", type:"contract", pay:20000, payPeriod:"month", openings:1, closesOn: defaultClose() }; await loadJobs(); tab = "mine"; message = "Vacancy published."; }
    catch (e:any) { error = e.message; }
  }
  const reachable = (c: string) => /^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/.test(c) || c.replace(/\D/g, "").length >= 9;
  function checkContact() {
    cField = {};
    if (!cf.name.trim()) cField.name = "Please enter your name.";
    if (!reachable(cf.contact.trim())) cField.contact = "Enter a valid email address or phone number so we can reply.";
    if (cf.message.trim().length < 10) cField.message = "Please write at least 10 characters.";
    return Object.keys(cField).length === 0;
  }
  const mailto = () => `mailto:${SITE.email}?subject=${encodeURIComponent("Message from " + cf.name.trim())}&body=${encodeURIComponent(cf.message.trim() + "\n\n" + cf.name.trim() + " (" + cf.contact.trim() + ")")}`;
  async function sendContact(e: SubmitEvent) {
    e.preventDefault();
    if (cSending) return;
    cError = ""; cUnavailable = false;
    if (!checkContact()) return;
    cSending = true;
    try {
      await api.contact({ name: cf.name.trim(), contact: cf.contact.trim(), message: cf.message.trim(), website: cf.website });
      cDone = true;
    } catch (err: any) {
      cUnavailable = err instanceof ApiUnavailableError;
      cError = err?.message || "We could not send your message. Please try again.";
    } finally {
      cSending = false;
    }
  }
  function anotherMessage() { cf = { name: "", contact: "", message: "", website: "" }; cDone = false; cError = ""; cField = {}; }
  async function respond(id: string, accept: boolean) { await act(api.respond(id, accept)); await loadApplications(); }
  onMount(() => {
    const change = () => { page = location.hash.slice(1); window.scrollTo(0,0); };
    window.addEventListener("hashchange", change);
    (async () => {
      if (getToken()) { try { session = await api.me(); } catch { setToken(null); } }
      ready = true; await loadStats();
      if (session) { await loadJobs(); if (session.user.role === "seeker") await loadApplications(); if (session.user.role === "admin") await loadAdmin(); }
    })();
    return () => window.removeEventListener("hashchange", change);
  });
  $: if (session?.user.role === "seeker" && session.seeker) profile = { headline: session.seeker.headline || "", email: session.seeker.email || "", area: session.seeker.area || "", education: session.seeker.education || "", years: session.seeker.years || 0, expectedPay: session.seeker.expectedPay || 0, portfolio: session.seeker.portfolio || "", experience: session.seeker.experience || "", about: session.seeker.about || "", available: session.seeker.available, skills: (session.seeker.skills || []).join(", "), tech: (session.seeker.tech || []).join(", "), languages: (session.seeker.languages || []).join(", ") };
  $: if (session?.user.role === "seeker" && tab === "mine") loadApplications();
  $: if (session?.user.role === "admin" && tab === "admin" && !overview) loadAdmin();
</script>

<svelte:head>
  <title>Fursa — Find work. Build your future.</title>
  <meta name="description" content="Fursa connects Kenyan job seekers with trusted employers and opportunities close to home." />
</svelte:head>

<header class="topbar">
  <div class="nav wrap">
    <a class="brand" href="#" onclick={() => go("")}><span class="brand-mark">F</span><span>fursa<span class="period">.</span></span></a>
    <nav aria-label="Main navigation">
      <a href="#" class:active={!page} onclick={() => go("")}>Home</a>
      <a href="#about" class:active={page === "about"} onclick={() => go("about")}>About</a>
      <a href="#contact" class:active={page === "contact"} onclick={() => go("contact")}>Contact</a>
    </nav>
    <div class="nav-user">
      {#if session}
        <span class="user-name">{session.user.name}</span><button class="btn btn-outline btn-small" onclick={signOut}>Sign out</button>
      {:else}
        <button class="btn btn-primary btn-small" onclick={() => { go(""); document.getElementById("auth-card")?.scrollIntoView({behavior:"smooth"}); }}>Sign in</button>
      {/if}
    </div>
  </div>
</header>

{#if !ready}
  <main class="wrap loading">Preparing your workspace…</main>
{:else if page === "privacy"}
  <Legal kind="privacy" />
{:else if page === "terms"}
  <Legal kind="terms" />
{:else if page === "about"}
  <main>
    <section class="inner-hero"><div class="wrap"><span class="eyebrow">OUR PURPOSE</span><h1>Opportunity should be<br /><em>within reach.</em></h1><p>Fursa is built to make finding work and finding the right people simpler, fairer and more local.</p></div></section>
    <section class="wrap content-narrow prose"><h2>Made for the way Kenya works.</h2><p>From a first job to the next step in a career, people deserve a clear way to discover opportunities. Employers deserve a better way to find capable people without unnecessary friction.</p><p>Fursa brings vacancies, candidate profiles and applications into one straightforward place. We believe good work starts with a good connection.</p><a class="text-link" href="#contact">Talk to our team →</a></section>
  </main>
{:else if page === "status"}
  <main>
    <section class="wrap content-narrow prose">
      <h2>Connection check</h2>
      <p class="muted">Website address: <b>{location.origin}</b><br />API address: <b>{apiBase || location.origin}</b>/api</p>
      {#if health === "checking"}<p class="notice">Checking the server…</p>
      {:else if health === "ok"}<p class="notice success" role="status">Connected. The Fursa API is answering.</p>
        {#if saveError}<p class="notice error" role="alert">The server could not save data: {saveError}</p>
        {:else if storage === "postgres"}<p class="notice success">Data is stored in Postgres and will be kept across restarts.</p>
        {:else}<p class="notice error" role="alert">Data is saved to a temporary file on the server. Free hosts erase it when the server sleeps or restarts, so accounts and messages can disappear. Set <code>DATABASE_URL</code> to a Postgres database (see the README).</p>{/if}
        {#if sms}<p class="notice success">SMS is on: phone verification and password reset by SMS are active.</p>{:else}<p class="notice">SMS is off. Phone verification and password reset by SMS are switched off until you set <code>AT_USER</code> and <code>AT_KEY</code>.</p>{/if}
      {:else}<p class="notice error" role="alert">{health === "unreachable" ? "The API address did not answer." : "That address answered, but it is not the Fursa API (HTTP " + health.split(":")[1] + ")."}</p>
        <p>Deploy the Go server (see the README, section "Deploying"), then set <code>window.FURSA_API_URL = "https://your-api-address"</code> in <code>web/public/config.js</code>, commit and redeploy the website.</p>{/if}
      <button class="btn btn-outline btn-small" onclick={checkHealth}>Check again</button>
    </section>
  </main>
{:else if page === "contact"}
  <main>
    <section class="inner-hero"><div class="wrap"><span class="eyebrow">GET IN TOUCH</span><h1>We’re here to<br /><em>help you move forward.</em></h1><p>Questions, feedback or partnership ideas? We’d love to hear from you.</p></div></section>
    <section class="wrap contact-layout">
      <div class="contact-side">
        <h2>Start a conversation.</h2>
        <p class="muted">For partnerships, employer support or general questions, send us a note and include the best way to reach you.</p>
        <div class="info-list">
          <a class="info-card" href={"mailto:" + SITE.email}><span class="info-label">EMAIL</span><strong>{SITE.email}</strong><small>Best for detailed questions</small></a>
          {#if SITE.phone}<a class="info-card" href={"tel:" + SITE.phone.replace(/\s/g, "")}><span class="info-label">PHONE</span><strong>{SITE.phone}</strong></a>{/if}
          <div class="info-card"><span class="info-label">BASED IN</span><strong>{SITE.city}</strong></div>
          <div class="info-card"><span class="info-label">HOURS</span><strong>{SITE.hours}</strong><small>We reply within two working days.</small></div>
        </div>
      </div>
      {#if cDone}
        <div class="surface contact-form contact-success" role="status"><div class="tick" aria-hidden="true">✓</div><h3>Message sent</h3><p>Thank you, {cf.name.trim()}. We will reply to <b>{cf.contact.trim()}</b> within two working days.</p><button class="btn btn-outline" type="button" onclick={anotherMessage}>Send another message</button></div>
      {:else}
        <form class="surface contact-form" onsubmit={sendContact} novalidate>
          <label>Your name<input name="name" autocomplete="name" maxlength="100" bind:value={cf.name} aria-invalid={!!cField.name} />{#if cField.name}<span class="field-error">{cField.name}</span>{/if}</label>
          <label>Email or phone<input name="contact" autocomplete="email" maxlength="100" bind:value={cf.contact} aria-invalid={!!cField.contact} />{#if cField.contact}<span class="field-error">{cField.contact}</span>{/if}</label>
          <label>Your message<textarea name="message" rows="6" maxlength="2000" bind:value={cf.message} aria-invalid={!!cField.message}></textarea><span class="counter">{cf.message.length}/2000</span>{#if cField.message}<span class="field-error">{cField.message}</span>{/if}</label>
          <input class="hp" name="website" tabindex="-1" autocomplete="off" aria-hidden="true" bind:value={cf.website} />
          <button class="btn btn-primary btn-full" type="submit" disabled={cSending}>{cSending ? "Sending…" : "Send message"} <span>→</span></button>
          {#if cError}
            <div class="notice error" role="alert">{cError}{#if cUnavailable}<br />You can still reach us: <a class="text-link" href={mailto()}>send this message by email instead</a>.{/if}</div>
          {/if}
        </form>
      {/if}
    </section>
  </main>
{:else if !session}
  <main>
    <section class="hero"><div class="hero-orb orb-one"></div><div class="hero-orb orb-two"></div><div class="wrap hero-grid">
      <div class="hero-copy"><span class="eyebrow">KENYA’S OPPORTUNITY NETWORK</span><h1>Find work that<br />moves you <em>forward.</em></h1><p>Real opportunities. Skilled people. Better connections. Your next chapter starts here.</p><div class="hero-actions"><a class="btn btn-primary btn-large" href="#auth-card" onclick={() => authMode="register"}>Get started <span>→</span></a><a class="hero-link" href="#about">Discover Fursa <span>↗</span></a></div><div class="trust-line"><span class="avatar-stack"><i>D</i><i>J</i><i>M</i></span><span>Connecting talent with opportunity across Kenya</span></div></div>
      <div class="hero-card"><div class="hero-card-top"><span class="live-dot"></span><span>THE FURSA NETWORK</span><span class="card-spark">✳</span></div><div class="hero-card-main"><span class="eyebrow">A BETTER WAY TO GET THERE</span><h2>Talent meets<br /><em>possibility.</em></h2><div class="mini-stat"><div><strong>{stats.openVacancies ?? "—"}</strong><span>Open opportunities</span></div><div><strong>{stats.seekers ?? "—"}</strong><span>Job seekers</span></div></div></div><div class="hero-card-foot"><span>Built for Kenya</span><span>↗</span></div></div>
    </div></section>
    <section class="wrap stats-strip"><div><strong>{stats.openVacancies ?? "—"}</strong><span>Open vacancies</span></div><div><strong>{stats.seekers ?? "—"}</strong><span>People on Fursa</span></div><div><strong>{stats.hires ?? "—"}</strong><span>Successful hires</span></div><div class="strip-note">A more direct path<br />to meaningful work.</div></section>
    <section class="wrap how-section"><div class="section-heading"><span class="eyebrow">HOW IT WORKS</span><h2>Good things happen<br />when we <em>connect.</em></h2></div><div class="steps-grid"><article><span>01</span><h3>Create your profile</h3><p>Showcase your skills, experience and the kind of work you’re looking for.</p></article><article><span>02</span><h3>Discover opportunities</h3><p>Explore vacancies from employers looking for people like you.</p></article><article><span>03</span><h3>Make your next move</h3><p>Apply, connect with employers and take the next step in your journey.</p></article></div></section>
    <section class="auth-section" id="auth-card"><div class="wrap auth-grid"><div><span class="eyebrow">YOUR NEXT CHAPTER</span><h2>Let’s get<br /><em>started.</em></h2><p>Whether you’re looking for your next role or the right person for your team, there’s a place for you here.</p><div class="auth-points"><span>✓ Free to join</span><span>✓ Built for Kenyan employers</span><span>✓ Simple, direct applications</span></div></div>
      {#if showForgot}<div class="surface auth-card"><ForgotPassword phone={auth.phone} onback={() => { showForgot = false; }} /></div>{:else}<form class="surface auth-card" onsubmit={(e) => { e.preventDefault(); signIn(); }}>
        <div class="auth-tabs"><button type="button" class:chosen={authMode==="login"} onclick={() => {authMode="login";error="";}}>Sign in</button><button type="button" class:chosen={authMode==="register"} onclick={() => {authMode="register";error="";}}>Create account</button></div>
        <h3>{authMode==="login" ? "Welcome back." : "Join the Fursa network."}</h3><p class="muted">{authMode==="login" ? "Sign in to continue where you left off." : "A few details and you’re on your way."}</p>
        {#if authMode==="register"}<label>I’m joining as<select bind:value={auth.role}><option value="seeker">Job seeker</option><option value="employer">Employer</option></select></label><label>{auth.role==="employer" ? "Business name" : "Full name"}<input bind:value={auth.name} required /></label>{#if auth.role==="seeker"}<label>Your area<input bind:value={auth.area} placeholder="e.g. Nairobi" /></label><label>Skills, separated by commas<input bind:value={auth.skills} placeholder="e.g. sales, driving, design" /></label>{/if}{/if}
        <label>Phone number<input bind:value={auth.phone} placeholder="07…" autocomplete="tel" required /></label><label>Password<input type="password" bind:value={auth.password} minlength="8" autocomplete={authMode === "login" ? "current-password" : "new-password"} required /></label>{#if authMode==="register"}<label class="consent"><input type="checkbox" bind:checked={auth.consent} /><span>I am 18 or older and I accept the <a href="#privacy">Privacy Policy</a> and <a href="#terms">Terms of Use</a>.</span></label>{/if}
        {#if error}<p class="error">{error}</p>{/if}<button class="btn btn-primary btn-full">{authMode==="login" ? "Sign in" : "Create my account"} <span>→</span></button>{#if authMode==="login"}<button type="button" class="link-btn" onclick={() => { showForgot = true; error = ""; }}>Forgot your password?</button>{/if}
      </form>{/if}
    </div></section>
  </main>
{:else}
  <main class="wrap dashboard">
    <div class="dashboard-heading"><div><span class="eyebrow">YOUR FURSA WORKSPACE</span><h1>Hello, {session.user.name.split(" ")[0]}<span class="period">.</span></h1><p class="muted">Here’s what’s happening in your network today.</p></div><div class="dash-date">KENYA · OPPORTUNITY STARTS HERE</div></div>
    <div class="metric-grid"><div class="metric-card"><span>OPEN VACANCIES</span><strong>{stats.openVacancies ?? 0}</strong><small>Opportunities available</small></div><div class="metric-card"><span>JOB SEEKERS</span><strong>{stats.seekers ?? 0}</strong><small>People in the network</small></div><div class="metric-card"><span>SUCCESSFUL HIRES</span><strong>{stats.hires ?? 0}</strong><small>New beginnings</small></div></div>
    {#if error}<div class="notice error">{error}</div>{/if}{#if message}<div class="notice success">{message}</div>{/if}{#if session?.user.unverified}<PhoneVerify phone={session.user.phone} onverified={(s) => { session = s; }} />{/if}
    {#if session.user.role === "admin"}
      <div class="dash-tabs"><button class:current={tab==="admin"} onclick={() => {tab="admin";loadAdmin();}}>Administration</button></div>
      {#if overview}
        <section class="surface dash-panel"><div class="panel-heading"><div><span class="eyebrow">MODERATION</span><h2>Reported vacancies <small>({overview.reports.length})</small></h2></div></div>
          {#each overview.reports as r}<article class="job-row"><div><h3>{r.vacancy.title}</h3><p>{r.vacancy.employer} · {r.reason || "No reason supplied"}</p></div><div class="inline-actions"><button class="btn btn-danger btn-small" onclick={() => {if(confirm("Remove this vacancy and its applications?")) act(api.adminRemove(r.vacancy.id).then(loadAdmin));}}>Remove</button><button class="btn btn-outline btn-small" onclick={() => act(api.adminDismiss(r.id).then(loadAdmin))}>Dismiss</button></div></article>{:else}<p class="empty-state">No open reports. All clear.</p>{/each}
        </section>
        <section class="surface dash-panel"><div class="panel-heading"><div><span class="eyebrow">INBOX</span><h2>Messages <small>({overview.messages.length})</small></h2></div></div>
          {#each overview.messages as m}<article class="job-row"><div><h3>{m.name} <small>{m.contact}</small></h3><p>{m.message}</p><small>{fmt(m.createdAt)}</small></div><button class="btn btn-outline btn-small" onclick={() => act(api.adminDeleteMessage(m.id).then(loadAdmin))}>Delete</button></article>{:else}<p class="empty-state">No messages yet.</p>{/each}
        </section>
        <section class="surface dash-panel"><div class="panel-heading"><div><span class="eyebrow">PEOPLE</span><h2>Accounts <small>({overview.users.length})</small></h2></div><button class="btn btn-outline btn-small" onclick={() => openCV("/admin/backup", "fursa-backup.json").catch((e) => { error = e.message; })}>Download backup</button></div><div class="table-wrap"><table><thead><tr><th>Name</th><th>Phone</th><th>Role</th><th>Access</th></tr></thead><tbody>{#each overview.users as u}<tr><td>{u.name}</td><td>{u.phone}</td><td>{u.role}{#if u.unverified} <span class="status-pill closed">unverified</span>{/if}</td><td>{#if u.role!=="admin"}<button class="btn btn-outline btn-small" onclick={() => act(api.adminSuspend(u.id,!u.suspended).then(loadAdmin))}>{u.suspended?"Restore":"Suspend"}</button> <button class="btn btn-quiet btn-small" onclick={() => tempPw(u)}>Temp password</button>{:else}Administrator{/if}</td></tr>{/each}</tbody></table></div></section>
        <section class="surface dash-panel"><div class="panel-heading"><div><span class="eyebrow">LISTINGS</span><h2>All vacancies <small>({overview.vacancies.length})</small></h2></div></div><div class="table-wrap"><table><thead><tr><th>Title</th><th>Employer</th><th>Area</th><th>Status</th><th></th></tr></thead><tbody>{#each overview.vacancies as v}<tr><td>{v.title}</td><td>{v.employer}</td><td>{v.area}</td><td>{v.open?"Open":"Closed"}</td><td><button class="btn btn-danger btn-small" onclick={() => {if(confirm("Remove this vacancy?")) act(api.adminRemove(v.id).then(loadAdmin));}}>Remove</button></td></tr>{/each}</tbody></table></div></section>
      {/if}
    {:else if session.user.role === "employer"}
      <div class="dash-tabs"><button class:current={tab==="mine"} onclick={() => {tab="mine";loadJobs();}}>Your vacancies</button><button class:current={tab==="post"} onclick={() => tab="post"}>Post a vacancy <span>＋</span></button></div>
      {#if tab==="post"}
        <section class="surface dash-panel"><div class="panel-heading"><div><span class="eyebrow">NEW OPPORTUNITY</span><h2>Find your next great hire.</h2><p class="muted">Share the details so the right people can find you.</p></div></div>
          <form class="form-grid" onsubmit={(e) => {e.preventDefault();postJob();}}><label>Job title<input bind:value={post.title} required placeholder="e.g. Solar installation technician" /></label><label>Location / area<input bind:value={post.area} required /></label><label>Skills needed<input bind:value={post.skills} placeholder="wiring, customer service" /></label><label>Number of openings<input type="number" min="1" bind:value={post.openings} /></label><label>Employment type<select bind:value={post.type}><option value="casual">Casual</option><option value="contract">Contract</option><option value="permanent">Permanent</option></select></label><label>Pay in KES<input type="number" min="0" bind:value={post.pay} /></label><label>Pay period<select bind:value={post.payPeriod}><option value="day">Per day</option><option value="month">Per month</option></select></label><label>Closing date<input type="date" bind:value={post.closesOn} min={today()} required /></label><label class="wide">Job description<textarea rows="4" bind:value={post.description} placeholder="Describe the role and responsibilities…"></textarea></label><div class="wide"><button class="btn btn-primary">Publish vacancy <span>→</span></button></div></form>
        </section>
      {:else}
        {#each vacancies as v}
          <section class="surface dash-panel job-card"><div class="job-top"><div><span class="eyebrow">{v.area} · {v.type}</span><h2>{v.title}</h2><p class="muted">{pay(v)} · {v.hired} of {v.openings} hired{#if v.closesAt} · {v.open ? "closes" : "closed"} {shortDate(v.closesAt)}{/if}</p></div><span class:closed={!v.open} class="status-pill">{v.open?"Accepting applications":v.expired?"Expired":"Closed"}</span></div>
            <div class="job-actions"><button class="btn btn-outline btn-small" onclick={() => loadPanel(v,"applicants")}>Applicants ({v.applicants})</button>{#if v.open}<button class="btn btn-outline btn-small" onclick={() => loadPanel(v,"suggestions")}>Suggested people</button><button class="btn btn-quiet btn-small" onclick={() => act(api.close(v.id))}>Close vacancy</button>{/if}{#if v.hired < v.openings}<button class="btn btn-outline btn-small" onclick={() => act(api.extend(v.id, 14).then(loadJobs))}>{v.open ? "Extend 14 days" : "Reopen for 14 days"}</button>{/if}</div>
            {#if panel[v.id]==="applicants"}<div class="people-list">{#each applicants[v.id] || [] as a}<article class="candidate"><div class="candidate-main"><h3>{a.seeker.name} <span class="status-pill">{a.status}</span></h3><p>{a.seeker.area} · Match score {a.score}</p>{#if a.seeker.headline}<p>{a.seeker.headline}</p>{/if}<p class="muted">{[a.seeker.education,a.seeker.years? a.seeker.years+" years experience":"",a.seeker.expectedPay?"Expected KES "+a.seeker.expectedPay.toLocaleString()+"/month":"",(a.seeker.languages||[]).join(", ")].filter(Boolean).join(" · ")}</p><p class="chips">{[...(a.seeker.skills||[]),...(a.seeker.tech||[])].map(x => x).join(" · ")}</p>{#if a.note}<p>Cover note: {a.note}</p>{/if}{#if a.seeker.experience}<details><summary>Experience</summary><p>{a.seeker.experience}</p></details>{/if}{#if a.unlocked}<p>Contact: <b>{a.seeker.phone}</b> {a.seeker.email}</p>{#if a.seeker.cvName}<button class="btn btn-outline btn-small" onclick={() => openCV("/applications/"+a.id+"/cv",a.seeker.cvName)}>Download CV</button>{/if}{:else}<p class="muted">Contact details and CV unlock when shortlisted.</p>{/if}
              {#if a.interview}<p>Interview: {fmt(a.interview.at)} · {a.interview.mode} · {a.interview.location} · {a.interview.response || "Awaiting response"}</p>{/if}
              {#if interview[a.id]}<div class="form-grid compact"><label>Date and time<input type="datetime-local" bind:value={interview[a.id].at} /></label><label>Format<select bind:value={interview[a.id].mode}><option value="in-person">In person</option><option value="phone">Phone</option><option value="video">Video</option></select></label><label>Location / call link<input bind:value={interview[a.id].location} /></label><label>Notes<input bind:value={interview[a.id].notes} /></label><button class="btn btn-primary btn-small" onclick={() => {act(api.interview(a.id,interview[a.id]));delete interview[a.id];}}>Send invitation</button></div>{/if}
            </div><div class="candidate-actions">{#if a.status!=="hired" && a.status!=="rejected"}<button class="btn btn-outline btn-small" onclick={() => interview[a.id]={at:"",mode:"in-person",location:"",notes:""}}>{a.interview?"Reschedule":"Invite"}</button>{#if a.status==="new"}<button class="btn btn-outline btn-small" onclick={() => act(api.setStatus(a.id,"shortlisted"))}>Shortlist</button>{/if}<button class="btn btn-primary btn-small" onclick={() => act(api.setStatus(a.id,"hired"))}>Hire</button><button class="btn btn-quiet btn-small" onclick={() => act(api.setStatus(a.id,"rejected"))}>Reject</button>{/if}</div></article>{:else}<p class="empty-state">No applicants yet.</p>{/each}</div>{:else if panel[v.id]==="suggestions"}<div class="people-list">{#each suggestions[v.id] || [] as s}<article class="candidate"><div><h3>{s.name}</h3><p>{s.area} · Match score {s.score}</p><p class="chips">{(s.skills||[]).join(" · ")}</p></div><button class="btn btn-outline btn-small" disabled={s.invited} onclick={() => act(api.invite(v.id,s.id))}>{s.invited?"Invited":"Invite to apply"}</button></article>{:else}<p class="empty-state">No matching job seekers available yet.</p>{/each}</div>{/if}
          </section>
        {:else}<section class="surface empty-panel"><h2>Your next hire starts here.</h2><p class="muted">Post your first vacancy and start meeting skilled people.</p><button class="btn btn-primary" onclick={() => tab="post"}>Post a vacancy →</button></section>{/each}
      {/if}
    {:else}
      <div class="dash-tabs"><button class:current={tab==="find"} onclick={() => tab="find"}>Find work</button><button class:current={tab==="mine"} onclick={() => {tab="mine";loadApplications();}}>My applications ({applications.length})</button><button class:current={tab==="profile"} onclick={() => tab="profile"}>My profile</button></div>
      {#if tab==="find"}
        <section class="surface search-panel"><div class="search-fields"><label>What kind of work?<input bind:value={query} oninput={loadJobs} placeholder="Job title, skill or keyword" /></label><label>Where?<input bind:value={area} oninput={loadJobs} placeholder="Town, county or area" /></label><button class="btn btn-primary" onclick={loadJobs}>Search jobs</button></div></section>
        {#each vacancies as v}<article class="surface vacancy-card"><div class="job-top"><div><span class="eyebrow">{v.area} · {v.type}</span><h2>{v.title}</h2><p class="muted">{v.employer} · {pay(v)}{#if v.closesAt} · closes {shortDate(v.closesAt)}{/if}</p></div>{#if v.score>=4}<span class="match-pill">GOOD MATCH</span>{/if}</div>{#if v.description}<p>{v.description}</p>{/if}<div class="chips">{(v.skills||[]).map(s=>s).join(" · ")}</div>{#if v.applied}<span class="status-pill applied">Application sent</span>{:else if selected[v.id]}<div class="apply-box"><label>Cover note<textarea rows="3" bind:value={coverNote[v.id]} placeholder="Tell the employer why you’re a good fit…"></textarea></label><div class="inline-actions"><button class="btn btn-primary btn-small" onclick={() => apply(v)}>Send application</button><button class="btn btn-quiet btn-small" onclick={() => selected[v.id]=""}>Cancel</button></div></div>{:else}<button class="btn btn-primary btn-small" onclick={() => selected[v.id]="apply"}>Apply now →</button>{/if}<button class="report-link" onclick={async () => {const reason=prompt("What is wrong with this vacancy?");if(reason!==null) act(api.report(v.id,reason).then(()=>message="Thanks. Our team will review this vacancy."));}}>Report listing</button></article>{:else}<div class="empty-panel"><h2>No matching vacancies yet.</h2><p class="muted">Try another keyword or area, or check back soon.</p></div>{/each}
      {:else if tab==="mine"}
        {#each applications as a}<article class="surface vacancy-card"><div class="job-top"><div><span class="eyebrow">{a.vacancy.area}</span><h2>{a.vacancy.title}</h2><p class="muted">{a.vacancy.employer} · {pay(a.vacancy)}</p></div><span class="status-pill">{a.status}</span></div>{#if a.interview}<div class="interview-box"><h3>Interview invitation</h3><p>{fmt(a.interview.at)} · {a.interview.mode}</p><p>{a.interview.location}</p>{#if a.interview.notes}<p>{a.interview.notes}</p>{/if}{#if a.interview.response}<p>You {a.interview.response} this invitation.</p>{:else}<div class="inline-actions"><button class="btn btn-primary btn-small" onclick={() => respond(a.id,true)}>Accept invitation</button><button class="btn btn-outline btn-small" onclick={() => respond(a.id,false)}>Decline</button></div>{/if}</div>{/if}</article>{:else}<div class="empty-panel"><h2>Your next opportunity is out there.</h2><p class="muted">When you apply for a vacancy, you’ll be able to track it here.</p><button class="btn btn-primary" onclick={() => tab="find"}>Explore vacancies →</button></div>{/each}
      {:else}
        {#if session.seeker}
          <section class="surface dash-panel"><div class="panel-heading"><div><span class="eyebrow">YOUR PROFILE</span><h2>Make your experience count.</h2><p class="muted">A complete profile helps employers understand what you bring.</p></div></div>
            <form class="form-grid" onsubmit={(e)=>{e.preventDefault();saveProfile();}}><label class="wide">Professional headline<input bind:value={profile.headline} placeholder="e.g. Experienced customer service assistant" /></label><label>Email<input type="email" bind:value={profile.email} /></label><label>Area / location<input bind:value={profile.area} /></label><label>Education<select bind:value={profile.education}><option value="">Select education</option>{#each ["Primary","Secondary (KCSE)","Certificate or TVET","Diploma","Bachelor's degree","Master's or higher"] as x}<option>{x}</option>{/each}</select></label><label>Years of experience<input type="number" min="0" bind:value={profile.years} /></label><label>Expected monthly pay (KES)<input type="number" min="0" bind:value={profile.expectedPay} /></label><label>Portfolio / LinkedIn<input bind:value={profile.portfolio} placeholder="https://" /></label><label class="wide">Skills (comma separated)<input bind:value={profile.skills} placeholder="sales, driving, customer service" /></label><label class="wide">Languages, frameworks and tools<input bind:value={profile.tech} placeholder="Excel, Git, Python" /></label><label class="wide">Spoken languages<input bind:value={profile.languages} placeholder="English, Kiswahili" /></label><label class="wide">Work experience<textarea rows="4" bind:value={profile.experience}></textarea></label><label class="wide">About you<textarea rows="4" bind:value={profile.about}></textarea></label><label class="wide check-label"><input type="checkbox" bind:checked={profile.available} /> I am available to start work</label><div class="wide cv-upload"><div><b>Your CV</b><p class="muted">{session.seeker.cvName ? "Uploaded: "+session.seeker.cvName : "PDF, DOC or DOCX, up to 5 MB."}</p></div><div>{#if session.seeker.cvName}<button type="button" class="btn btn-outline btn-small" onclick={() => openCV("/cv",session?.seeker?.cvName || "cv")}>Download CV</button>{/if}<label class="btn btn-outline btn-small upload-label">{session.seeker.cvName?"Replace CV":"Upload CV"}<input type="file" accept=".pdf,.doc,.docx" onchange={async(e)=>{const f=(e.currentTarget as HTMLInputElement).files?.[0];if(f)try{await uploadCV(f);await refresh();message="CV uploaded.";}catch(err:any){error=err.message;}}} /></label></div></div><div class="wide"><button class="btn btn-primary">Save profile <span>→</span></button></div></form>
          </section>
        {/if}
      {/if}
    {/if}
    <AccountPanel role={session?.user.role ?? ""} signedOut={signOut} />
  </main>
{/if}

<footer class="footer"><div class="wrap footer-main"><div><a class="brand footer-brand" href="#"><span class="brand-mark">F</span><span>fursa<span class="period">.</span></span></a><p>Connecting Kenyan talent with meaningful work, one opportunity at a time.</p></div><div><span class="eyebrow">EXPLORE</span><a href="#about">About Fursa</a><a href="#contact">Contact</a><a href="#privacy">Privacy Policy</a><a href="#terms">Terms of Use</a></div><div><span class="eyebrow">A BETTER WAY FORWARD</span><p>Built for people. Designed for opportunity.</p></div></div><div class="wrap footer-bottom"><span>© {new Date().getFullYear()} Fursa. All rights reserved.</span><span>Made for Kenya <b>♥</b></span></div></footer>
