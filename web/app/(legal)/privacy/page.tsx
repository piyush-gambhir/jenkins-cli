import type { Metadata } from 'next';
import Link from 'next/link';
import { LegalPage } from '@/components/legal-page';
import { createPageMetadata } from '@/lib/metadata';

export const metadata: Metadata = createPageMetadata({
  title: 'Privacy Policy',
  description:
    'Privacy practices for Jenkins CLI, an independent, unofficial open-source command-line client for Jenkins.',
  path: '/privacy',
});

export default function PrivacyPage() {
  return (
    <LegalPage
      title="Privacy Policy"
      effective="December 28, 2026"
      intro={
        <>
          Jenkins CLI (the <code>jenkins</code> command-line tool) is an open-source
          program that runs entirely on your own computer. It does <strong>not</strong>{' '}
          collect, transmit, or store your personal data on any server operated by the
          maintainer.
        </>
      }
    >
      <h2>1. No data collection</h2>
      <p>
        The CLI runs locally on your machine. The maintainer operates <strong>no backend
        servers</strong> and receives <strong>no data</strong> from your use of the tool.
        There is no analytics, no telemetry, no tracking, and no advertising. The one exception
        is a bug report you (or an agent you run) choose to file with{' '}
        <code>jenkins report-bug</code>, described under Network connections.
      </p>

      <h2>2. Credentials &amp; local storage</h2>
      <p>
        When you sign in, your Jenkins address, username and API token are stored{' '}
        <strong>only on your device</strong>, in a local configuration file in your home
        directory (typically <code>~/.config/jenkins-cli/config.yaml</code>, created with
        owner-only <code>0600</code> permissions). The CLI sends them only to the Jenkins
        server you configure, never to the maintainer.
      </p>
      <p>
        The CLI also keeps, next to its configuration and readable only by you,{' '}
        <code>update-check.json</code> (when it last looked for a new release and what it
        found), <code>last-failure.json</code> (the last failed command, values removed and
        error scrubbed) and <code>reports.json</code> (when reports were filed, to limit them
        to five a day). The last two support <code>jenkins report-bug</code>.
      </p>

      <h2>3. Network connections</h2>
      <p>The CLI makes outbound network requests only to:</p>
      <ul>
        <li>
          <strong>Your Jenkins instance</strong>, the server you configure, to perform the
          actions you explicitly request.
        </li>
        <li>
          <strong>GitHub</strong>, to check whether a newer release of the CLI is available,
          and, when you run <code>jenkins update</code>, to download the release archive and
          its checksums. The automatic check runs at most once a day and only when stderr is
          an interactive terminal (never when stderr is redirected or <code>CI</code> is set);
          turn it off with <code>JENKINS_NO_UPDATE_NOTIFIER=1</code> or{' '}
          <code>NO_UPDATE_NOTIFIER=1</code>. These requests carry the CLI version, and no
          credentials or Jenkins data.
        </li>
        <li>
          <strong>GitHub</strong>, only when you (or an agent you run) use{' '}
          <code>jenkins report-bug</code>: it files a bug report as a public issue on{' '}
          <code>piyush-gambhir/jenkins-cli</code> through your own GitHub CLI (<code>gh</code>),
          or prints a link for you to open. An open report with the same title gets a comment
          instead. The report holds your title and description, the CLI version, operating
          system, auth method and, if a command failed in the last 15 minutes, that command
          with every value removed, its error and the time. Tokens, emails, URLs, hosts, ids,
          names and quoted text are scrubbed from the error and from what you write. Preview it
          with <code>--dry-run</code>, leave the failed command out with <code>--no-last</code>,
          or turn reporting off with <code>NO_BUG_REPORTS=1</code> or{' '}
          <code>JENKINS_NO_BUG_REPORTS=1</code>.
        </li>
      </ul>
      <p>The maintainer is not a party to, and cannot observe, these connections, except the bug reports you choose to file.</p>

      <h2>4. Data you access through the tool</h2>
      <p>
        When authenticated, the CLI reads and writes data in your Jenkins instance using
        the permissions you grant, solely to execute the commands you run. That data is
        shown in your terminal (or written to files you specify) and is <strong>not</strong>{' '}
        retained, copied, or transmitted anywhere by the maintainer. A bug report you file
        carries only the scrubbed details described above.
      </p>

      <h2>5. Third parties</h2>
      <p>
        The maintainer does not sell, rent, or share any data. The tool integrates no
        third-party analytics or tracking SDKs. Your use of Jenkins is governed by that
        service provider&apos;s own privacy policy.
      </p>

      <h2>6. Children</h2>
      <p>This tool is a developer utility and is not directed at children under 13.</p>

      <h2>7. Changes to this policy</h2>
      <p>Any changes will be posted on this page with an updated effective date.</p>

      <h2>8. Contact</h2>
      <p>
        Questions about this policy? Contact <strong>Piyush Gambhir</strong> at{' '}
        <a href="mailto:developer.piyushgambhir@gmail.com">
          developer.piyushgambhir@gmail.com
        </a>
        , or see the <Link href="/contact">contact page</Link>.
      </p>
    </LegalPage>
  );
}
