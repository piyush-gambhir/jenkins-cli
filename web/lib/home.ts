import { site } from './site';

/** The words on the home page. */
export const home = {
  lede:
    'Your agent can start a build, follow the log and tell you which test broke. You never have to open Jenkins.',
  installNote: 'This gets the latest release and puts it on your machine.',
  structuredDescription: site.description,
  keywords: [
    'coding agent',
    'AI agent CLI',
    'agent harness',
    'MCP-free shell integration',
    'terminal automation',
    'jenkins automation',
  ],
  agent: {
    service: 'Jenkins',
    skillPath: 'jenkins/SKILL.md',
    skillCommand: 'npx skills add piyush-gambhir/jenkins-cli@jenkins',
    loginCommand: 'jenkins login',
    checkCommand: 'jenkins whoami -o json',
    resolveCommand: 'jenkins commands resolve -- job delete checkout',
    envPrefix: 'JENKINS',
    reads: ['build list', 'build log'],
    writes: ['job build', 'job delete'],
  },
  coversIntro: 'From a single build to the whole server.',
  areas: [
    {
      title: 'Jobs and builds',
      body: 'Find jobs in folders, start builds with parameters, follow the log, and see stages, tests and artifacts.',
      href: '/docs/commands/jobs-builds',
    },
    {
      title: 'Agents, views and queue',
      body: 'Manage build agents, group jobs into views, and see what’s waiting to run.',
      href: '/docs/commands/nodes-views-queue',
    },
    {
      title: 'Pipelines and server',
      body: 'Check a Jenkinsfile, answer pipeline prompts, and manage plugins, credentials and restarts.',
      href: '/docs/commands/pipelines-administration',
    },
    {
      title: 'Accounts',
      body: 'Sign in with a username and API token, and save each server as a profile.',
      href: '/docs/authentication',
    },
  ],
  steps: [
    {
      title: 'Sign in',
      body: 'Enter your Jenkins address, username and API token.',
      command: 'jenkins login',
    },
    {
      title: 'Try it',
      body: 'List every job, including the ones in folders.',
      command: 'jenkins job list --recursive',
    },
  ],
};
