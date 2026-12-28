export const site = {
  name: 'Jenkins CLI',
  binary: 'jenkins',
  logo: 'jenkins',
  repo: 'piyush-gambhir/jenkins-cli',
  tagline: 'Give your agent Jenkins',
  description:
    'An independent, unofficial open-source CLI for Jenkins. Manage jobs, builds, agents, queues, views, plugins, credentials, pipelines, and system operations, built for coding agents first.',
  accent: 'oklch(0.71 0.16 30)',
  accentHex: '#f57663',
  /** The one bright colour that plays against the accent. It must carry dark text. */
  highlight: 'oklch(0.89 0.18 98)',
  installCommand:
    'curl -sSfL https://raw.githubusercontent.com/piyush-gambhir/jenkins-cli/main/install.sh | sh',
  /** Page, link preview and post descriptions for the home page. */
  metadata: {
    description:
      'Independent, unofficial open-source Jenkins CLI, agent-ready and harness-agnostic, with JSON/YAML output, read-only safety, and no-input automation.',
    openGraph:
      'Independent, unofficial open-source Jenkins CLI, agent-ready and harness-agnostic, with JSON/YAML output, read-only safety, and no-input automation.',
    twitter:
      'Independent, unofficial open-source Jenkins CLI, agent-ready and harness-agnostic, with JSON/YAML output, read-only safety, and no-input automation.',
  },
  /** The first paragraph of llms.txt. */
  llmsIntro:
    'Jenkins CLI is agent-ready and harness-agnostic: it works with Claude Code, OpenAI Codex, Cursor, or any agent harness that can run shell commands. Structured JSON/YAML output, read-only safety mode, and no-input flags let coding agents manage Jenkins jobs, builds, and pipelines from the terminal.',
};
