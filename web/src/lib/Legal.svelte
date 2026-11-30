<script lang="ts">
  import { SITE } from "../site";
  export let kind: "privacy" | "terms";
  const UPDATED = "30 November 2026";
</script>

<main>
  <section class="inner-hero"><div class="wrap"><span class="eyebrow">LEGAL</span><h1>{kind === "privacy" ? "Privacy Policy" : "Terms of Use"}</h1><p>Last updated {UPDATED}</p></div></section>
  <section class="wrap legal-body">
  {#if kind === "privacy"}
    <p>This policy explains what personal information {SITE.legalName} (“Fursa”, “we”) collects on this website, why, who can see it, and the choices you have. We handle personal data in line with Kenya’s Data Protection Act, 2019.</p>
    <h2>What we collect</h2>
    <ul>
      <li><b>Account details:</b> your name (or business name), phone number, account type, and your password, which we store only as a hash.</li>
      <li><b>Job seekers:</b> the profile you write (area, headline, education, experience, skills, languages, expected pay, links, availability), an optional CV file, your applications and cover notes, and interview invitations.</li>
      <li><b>Employers:</b> vacancies you post and your decisions on applicants (shortlist, interview, hire, reject).</li>
      <li><b>Messages:</b> what you send through the contact form, and reports you make about vacancies.</li>
      <li><b>Technical data:</b> a sign-in token kept in your browser, and your IP address, which our servers use to limit abuse such as repeated login attempts and spam.</li>
    </ul>
    <h2>Why we use it</h2>
    <p>To run the service you asked for: matching job seekers and employers, handling applications and interviews, sending you SMS about your account and activity, keeping the platform secure, and reviewing reports. We rely on your consent and on the need to provide the service. We do not sell your data and we do not use it for advertising.</p>
    <h2>Who can see what</h2>
    <ul>
      <li>Employers can see the profile details of people who apply to their vacancies. Your <b>phone number, email and CV stay hidden</b> until an employer shortlists you, invites you to interview or hires you.</li>
      <li>Fursa administrators can see accounts, vacancies, reports and contact messages in order to moderate the platform and help users.</li>
      <li>Our service providers process data for us: website and server hosting, the database, SMS delivery and email delivery. Some of them may store data outside Kenya.</li>
      <li>We may disclose information where the law requires it.</li>
    </ul>
    <h2>How long we keep it</h2>
    <p>Until you delete your account. Deleting your account removes your profile, CV, applications and (for employers) your vacancies. Copies in backups are removed as those backups are replaced. Contact messages are kept until we delete them or you ask us to.</p>
    <h2>Your rights</h2>
    <p>You can see and correct your information in your profile, download a copy and delete your account from the “Account, privacy and your data” section of your dashboard, withdraw consent by deleting your account, and object to how we use your data by writing to us. If you are unhappy, you can complain to the Office of the Data Protection Commissioner in Kenya.</p>
    <h2>Security</h2>
    <p>Passwords are hashed, sign-in attempts and codes are rate limited, and contact details are hidden until shortlisting. No online service is perfectly secure, so please use a strong password and do not share your codes.</p>
    <h2>Children</h2>
    <p>Fursa is for people aged 18 and over. We do not knowingly collect data from children.</p>
    <h2>Contact us</h2>
    <p>Questions or requests about your data: <a href={"mailto:" + SITE.email}>{SITE.email}</a>. We will respond within a reasonable time. We may update this policy; the date above shows the latest version.</p>
  {:else}
    <p>By creating an account or using Fursa you agree to these terms and to our <a href="#privacy">Privacy Policy</a>.</p>
    <h2>Who may use Fursa</h2>
    <p>You must be 18 or older and give accurate information. You are responsible for your account and for keeping your password and SMS codes private.</p>
    <h2>What Fursa is</h2>
    <p>Fursa connects job seekers and employers. We are not the employer, we do not check every vacancy or applicant, and we cannot promise that you will find work or find the right person. Agreements about work are between you and the other party.</p>
    <h2>Rules for everyone</h2>
    <ul>
      <li>Do not post false, misleading or illegal content, or impersonate anyone.</li>
      <li>Do not harass, discriminate against, or threaten other users.</li>
      <li>Do not collect other people’s details for any purpose other than the hiring or job search they were shared for.</li>
      <li>Do not try to break, overload or misuse the service.</li>
    </ul>
    <h2>Rules for employers</h2>
    <ul>
      <li>Post only real vacancies that you are authorised to fill.</li>
      <li>Never ask a job seeker to pay a fee to apply, interview or be hired.</li>
      <li>Use applicants’ contact details and CVs only to consider them for the job.</li>
    </ul>
    <h2>Rules for job seekers</h2>
    <p>Keep your profile truthful. Do not upload a CV or documents that you do not have the right to share.</p>
    <h2>Moderation</h2>
    <p>Anyone can report a vacancy. We may remove content, suspend or delete accounts that break these terms, and report unlawful activity to the authorities.</p>
    <h2>Liability</h2>
    <p>Fursa is provided “as is”. To the extent allowed by law, we are not liable for losses arising from dealings between users, or from interruptions to the service.</p>
    <h2>Changes and law</h2>
    <p>We may update these terms and will change the date above when we do. Continued use means you accept the update. These terms are governed by the laws of Kenya.</p>
    <h2>Contact</h2>
    <p><a href={"mailto:" + SITE.email}>{SITE.email}</a></p>
  {/if}
  </section>
</main>
