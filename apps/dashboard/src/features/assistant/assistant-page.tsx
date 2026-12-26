import { Button } from '@codedock/ui/button';
import { Link } from '@tanstack/react-router';
import {
  ArrowRight,
  ArrowUpRight,
  Bot,
  Brain,
  Key,
  MessageSquare,
  Rocket,
  Server,
  ShieldCheck,
  Terminal,
} from 'lucide-react';
import { PageFrame } from '#/components/layout/page-frame';
import { PageHeader } from '#/components/layout/page-header';
import { useAiProviderStatus } from '#/hooks/use-ai';
import { AI_PERSONAS, type AiPersonaId } from '#/interfaces/ai';
import { useAiSidebarStore } from '#/stores/ai-sidebar-store';
import { AssistantIntroPreview } from './assistant-intro-preview';

function PersonaIcon({ icon, className }: { icon: string; className?: string }) {
  switch (icon) {
    case 'terminal':
      return <Terminal className={className} />;
    case 'shield-check':
      return <ShieldCheck className={className} />;
    case 'rocket':
      return <Rocket className={className} />;
    default:
      return <Bot className={className} />;
  }
}

function personaTone(icon: string): string {
  switch (icon) {
    case 'terminal':
      return 'bg-amber-500/10 text-amber-500';
    case 'shield-check':
      return 'bg-emerald-500/10 text-emerald-500';
    case 'rocket':
      return 'bg-blue-500/10 text-blue-500';
    default:
      return 'bg-primary/10 text-primary';
  }
}

export function AssistantPage() {
  const openSidebar = useAiSidebarStore((s) => s.openSidebar);
  const setPersona = useAiSidebarStore((s) => s.setPersona);
  const selectThread = useAiSidebarStore((s) => s.selectThread);
  const threads = useAiSidebarStore((s) => s.threads);
  const { status: providerStatus } = useAiProviderStatus();

  const hasProvider = Boolean(providerStatus?.activeProviderId);
  const recentThreads = threads.filter((t) => t.messages.length > 0).slice(0, 5);

  const handleLaunchPersona = (personaId: AiPersonaId) => {
    setPersona(personaId);
    openSidebar();
  };

  const handleOpenThread = (threadId: string) => {
    selectThread(threadId);
    openSidebar();
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="AI Agents"
        description="Launch specialist assistants to deploy, investigate logs, and review security."
        action={
          <div className="flex items-center gap-2">
            <Button asChild variant="outline" className="gap-2 rounded-lg">
              <Link to="/settings" search={{ tab: 'ai' } as never}>
                <Key className="size-4" />
                Configure models
              </Link>
            </Button>
            <Button onClick={() => openSidebar()} className="gap-2 rounded-lg">
              <Bot className="size-4" />
              Open co-pilot
            </Button>
          </div>
        }
      />

      <PageFrame
        rail={
          <div className="space-y-4">
            <section className="rounded-2xl border border-border/60 bg-card p-5">
              <div className="flex items-center justify-between gap-2">
                <h2 className="font-medium text-foreground text-sm">Model provider</h2>
                <span
                  className={`inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 font-medium text-[11px] ${
                    hasProvider
                      ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                      : 'bg-muted text-muted-foreground'
                  }`}
                >
                  <span
                    className={`size-1.5 rounded-full ${
                      hasProvider ? 'bg-emerald-500' : 'bg-muted-foreground/60'
                    }`}
                  />
                  {hasProvider ? 'Connected' : 'Not set'}
                </span>
              </div>
              <p className="mt-2 text-muted-foreground text-xs leading-relaxed">
                {hasProvider
                  ? `${providerStatus.activeProviderId}${
                      providerStatus.activeModel ? ` · ${providerStatus.activeModel}` : ''
                    }`
                  : 'Connect an OpenAI, Anthropic, Gemini, or custom OpenAI-compatible API key.'}
              </p>
              <Button asChild variant="outline" size="sm" className="mt-4 w-full rounded-lg">
                <Link to="/settings" search={{ tab: 'ai' } as never}>
                  {hasProvider ? 'Manage provider' : 'Add API key'}
                </Link>
              </Button>
            </section>

            <section className="rounded-2xl border border-border/60 bg-card p-5">
              <h2 className="font-medium text-foreground text-sm">Recent conversations</h2>
              {recentThreads.length === 0 ? (
                <p className="mt-2 text-muted-foreground text-xs leading-relaxed">
                  No conversations yet. Pick an agent to start a thread.
                </p>
              ) : (
                <div className="mt-3 divide-y divide-border/50">
                  {recentThreads.map((thread) => (
                    <button
                      key={thread.id}
                      type="button"
                      onClick={() => handleOpenThread(thread.id)}
                      className="group flex w-full items-center gap-2.5 py-2.5 text-left transition-colors hover:text-primary"
                    >
                      <MessageSquare className="size-3.5 shrink-0 text-muted-foreground group-hover:text-primary" />
                      <span className="min-w-0 flex-1 truncate font-medium text-xs text-foreground group-hover:text-primary">
                        {thread.title}
                      </span>
                      <ArrowRight className="size-3 shrink-0 text-muted-foreground/60" />
                    </button>
                  ))}
                </div>
              )}
            </section>

            <section className="rounded-2xl border border-border/60 bg-card p-5">
              <h2 className="font-medium text-foreground text-sm">Quick links</h2>
              <div className="mt-3 space-y-1">
                <Link
                  to="/settings"
                  search={{ tab: 'mcp' } as never}
                  className="flex items-center justify-between rounded-lg px-2 py-1.5 text-muted-foreground text-xs transition-colors hover:bg-muted/50 hover:text-foreground"
                >
                  <span className="flex items-center gap-2">
                    <Brain className="size-3.5" />
                    MCP servers
                  </span>
                  <ArrowUpRight className="size-3.5" />
                </Link>
                <Link
                  to="/servers"
                  className="flex items-center justify-between rounded-lg px-2 py-1.5 text-muted-foreground text-xs transition-colors hover:bg-muted/50 hover:text-foreground"
                >
                  <span className="flex items-center gap-2">
                    <Server className="size-3.5" />
                    Manage servers
                  </span>
                  <ArrowUpRight className="size-3.5" />
                </Link>
              </div>
            </section>
          </div>
        }
      >
        <div className="space-y-6">
          <section aria-labelledby="specialist-agents-title" className="space-y-3">
            <h2 id="specialist-agents-title" className="font-medium text-foreground text-sm">
              Specialist agents
            </h2>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              {AI_PERSONAS.map((persona) => (
                <button
                  key={persona.id}
                  type="button"
                  onClick={() => handleLaunchPersona(persona.id)}
                  className="group flex flex-col overflow-hidden rounded-2xl border border-border/60 bg-card text-left transition-colors hover:border-primary/40"
                >
                  <div className="flex flex-1 items-start gap-3 p-4">
                    <span
                      className={`flex size-9 shrink-0 items-center justify-center rounded-xl ${personaTone(persona.icon)}`}
                    >
                      <PersonaIcon icon={persona.icon} className="size-4" />
                    </span>
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between gap-2">
                        <p className="truncate font-medium text-foreground text-sm">
                          {persona.name}
                        </p>
                        {persona.readOnly && (
                          <span className="shrink-0 rounded-md bg-muted px-1.5 py-0.5 font-medium text-[10px] text-muted-foreground">
                            Read-only
                          </span>
                        )}
                      </div>
                      <p className="mt-1 text-muted-foreground text-xs leading-relaxed">
                        {persona.description}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center justify-between border-border/50 border-t bg-muted/20 px-4 py-2 text-muted-foreground text-xs transition-colors group-hover:text-foreground">
                    <span>{persona.systemHint}</span>
                    <ArrowRight className="size-3.5 shrink-0 transition-transform group-hover:translate-x-0.5" />
                  </div>
                </button>
              ))}
            </div>
          </section>

          <AssistantIntroPreview />
        </div>
      </PageFrame>
    </div>
  );
}
