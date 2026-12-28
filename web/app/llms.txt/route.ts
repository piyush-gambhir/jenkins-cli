import { agentSetup } from '@/lib/agent-setup';
import { source } from '@/lib/source';
import { llms } from 'fumadocs-core/source';
import { site } from '@/lib/site';
import { siteUrl } from '@/lib/shared';
import { getOtherSuiteProjects } from '@/lib/suite';

export const revalidate = false;

export async function GET() {
  const related = getOtherSuiteProjects(site.repo)
    .map(({ name, href }) => `- ${name}: ${href}`)
    .join('\n');

  const index = (await llms(source).index()).replace(
    /\]\((\/[^)]+)\)/g,
    (_match, path: string) => `](${siteUrl}${path})`,
  );

  return new Response(
    `${site.llmsIntro}\n\n${agentSetup}\n\n${index}\n\n## Related CLI projects\n\n${related}\n`,
  );
}
