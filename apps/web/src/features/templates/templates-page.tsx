import { Page } from '#/components/design/page';
import { PageHero } from '#/components/design/page-hero';
import { TemplateKeys } from '../home/pipeline/template-keys';
import { TemplateCatalog } from './template-catalog';

export function TemplatesPage() {
  return (
    <Page>
      <div className="grid grid-cols-1 items-center lg:grid-cols-[1.1fr_1fr]">
        <PageHero
          title="Start with the services your application needs."
          description="Explore database workflows and container recipes. Each guide explains the setup, persistence, and networking you need before deploying."
        />
        <div className="group/cell relative hidden h-[400px] overflow-hidden lg:block">
          <TemplateKeys />
        </div>
      </div>
      <TemplateCatalog />
    </Page>
  );
}
