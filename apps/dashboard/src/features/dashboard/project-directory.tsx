import { Link } from '@tanstack/react-router';
import { Plus, RefreshCw, Search, Server } from 'lucide-react';
import { useEffect, useMemo, useState } from 'react';
import { HelpMenu } from '#/components/layout/help-menu';
import { PageHeader } from '#/components/layout/page-header';
import { Button } from '@codedock/ui/button';
import { Input } from '@codedock/ui/input';
import { QueryErrorState } from '#/components/query-error-state';
import { ProjectCard } from '#/features/projects/project-card';
import {
  buildHostingFilterOptions,
  type ProjectHostingFilter,
  ProjectHostingFilters,
  projectMatchesHostingFilter,
} from '#/features/projects/project-hosting-filters';
import { ProjectListRow } from '#/features/projects/project-list-row';
import { type ProjectView, ProjectViewToggle } from '#/features/projects/project-view-toggle';
import { useListCanvasSummaries } from '#/hooks/use-canvas';
import { useAiSidebarStore } from '#/stores/ai-sidebar-store';
import { EmptyIllustration } from './empty-illustration';
import { ProjectEmptyState } from './project-empty-state';

const viewStorageKey = 'codedock-projects-view';

export function ProjectDirectory() {
  const { data, isLoading, isRefetching, isError, refetch } = useListCanvasSummaries();
  const aiSidebarOpen = useAiSidebarStore((s) => s.isOpen);
  const projects = data?.data || [];
  const [search, setSearch] = useState('');
  const [filter, setFilter] = useState<ProjectHostingFilter>({ kind: 'all' });
  const [view, setView] = useState<ProjectView>('grid');

  useEffect(() => {
    try {
      const saved = localStorage.getItem(viewStorageKey);
      if (saved === 'grid' || saved === 'list') setView(saved);
    } catch {
      /* Preferences are optional. */
    }
  }, []);

  const changeView = (next: ProjectView) => {
    setView(next);
    try {
      localStorage.setItem(viewStorageKey, next);
    } catch {
      /* Preferences are optional. */
    }
  };

  const filters = useMemo(() => buildHostingFilterOptions(projects), [projects]);
  const showFilters = filters.length > 1;
  const showServerCta = !projects.some((project) => project.deployTarget === 'server');
  const showSidebar = showFilters || showServerCta;
  const filtered = projects.filter(
    (project) =>
      projectMatchesHostingFilter(project, filter) &&
      [project.name, project.description].some((value) =>
        value?.toLowerCase().includes(search.toLowerCase())
      )
  );

  return (
    <div className="space-y-6 pb-20">
      <PageHeader
        title="Projects"
        description={
          isLoading
            ? 'Loading projects...'
            : `${projects.length} project${projects.length === 1 ? '' : 's'}`
        }
        action={
          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              size="icon"
              disabled={isRefetching}
              aria-label="Refresh projects"
              title="Refresh projects"
              onClick={() => void refetch()}
            >
              <RefreshCw className={`size-4 ${isRefetching ? 'animate-spin' : ''}`} />
            </Button>
            <Button asChild className="gap-2">
              <Link to="/library">
                <Plus className="h-4 w-4" />
                New project
              </Link>
            </Button>
            <HelpMenu />
          </div>
        }
      />

      {isLoading ? (
        <div
          className="divide-y divide-border/50 rounded-2xl border border-border/50 bg-card shadow-xs"
          aria-busy="true"
        >
          {Array.from({ length: 5 }, (_, index) => (
            <div key={index} className="flex animate-pulse items-center gap-4 px-5 py-4">
              <div className="size-10 rounded-xl bg-muted" />
              <div className="flex-1 space-y-2">
                <div className="h-4 w-32 rounded-lg bg-muted" />
                <div className="h-3 w-48 max-w-full rounded-lg bg-muted/60" />
              </div>
              <div className="h-6 w-16 rounded-full bg-muted/60" />
            </div>
          ))}
        </div>
      ) : isError ? (
        <QueryErrorState
          title="Projects are unavailable"
          description="Codedock could not load projects for the active workspace."
          onRetry={() => void refetch()}
        />
      ) : projects.length === 0 ? (
        <ProjectEmptyState />
      ) : (
        <div
          className={`grid grid-cols-1 gap-x-6 gap-y-4 ${
            showSidebar
              ? aiSidebarOpen
                ? '2xl:grid-cols-[minmax(0,1fr)_320px]'
                : 'lg:grid-cols-[minmax(0,1fr)_340px]'
              : ''
          }`}
        >
          <div
            className={`flex min-w-0 items-center divide-x divide-border/60 overflow-hidden rounded-xl border border-border/60 bg-card shadow-xs ${
              aiSidebarOpen ? '2xl:col-start-1 2xl:row-start-1' : 'lg:col-start-1 lg:row-start-1'
            }`}
          >
            <div className="relative min-w-0 flex-1">
              <Search className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                type="search"
                placeholder="Search projects…"
                aria-label="Search projects"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                className="h-10 rounded-none border-0 bg-transparent ps-10 pe-4 shadow-none focus-visible:ring-0"
              />
            </div>
            <div className="px-1.5">
              <ProjectViewToggle value={view} onChange={changeView} />
            </div>
            <button
              type="button"
              disabled={isRefetching}
              aria-label="Refresh projects"
              title="Refresh projects"
              onClick={() => void refetch()}
              className="flex h-10 w-10 shrink-0 items-center justify-center text-muted-foreground transition-colors hover:bg-muted/40 hover:text-foreground disabled:opacity-50"
            >
              <RefreshCw className={`size-4 ${isRefetching ? 'animate-spin' : ''}`} />
            </button>
          </div>

          <div
            className={`min-w-0 ${
              aiSidebarOpen ? '2xl:col-start-1 2xl:row-start-2' : 'lg:col-start-1 lg:row-start-2'
            }`}
          >
            {filtered.length > 0 ? (
              view === 'grid' ? (
                <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,20rem),1fr))] gap-3">
                  {filtered.map((project) => (
                    <ProjectCard key={project.id} project={project} />
                  ))}
                </div>
              ) : (
                <div className="divide-y divide-border/50 rounded-2xl border border-border/50 bg-card shadow-xs">
                  {filtered.map((project) => (
                    <ProjectListRow key={project.id} project={project} />
                  ))}
                </div>
              )
            ) : (
              <div className="flex min-h-80 flex-col items-center justify-center px-6 py-12 text-center">
                <EmptyIllustration className="relative mx-auto mb-6 h-40 w-56" />
                {search ? (
                  <p className="max-w-sm text-muted-foreground text-sm">
                    No projects found for &ldquo;{search}&rdquo;.
                  </p>
                ) : (
                  <>
                    <h2 className="mb-2 font-medium text-foreground text-xl">
                      No projects on this target
                    </h2>
                    <p className="max-w-sm text-muted-foreground text-sm leading-relaxed">
                      Nothing is deployed here yet. Import a repository or move a project to this
                      target to get started.
                    </p>
                  </>
                )}
              </div>
            )}
          </div>

          {showSidebar && (
            <aside
              className={`space-y-4 ${
                aiSidebarOpen
                  ? '2xl:sticky 2xl:top-6 2xl:col-start-2 2xl:row-span-2 2xl:row-start-1 2xl:self-start'
                  : 'lg:sticky lg:top-6 lg:col-start-2 lg:row-span-2 lg:row-start-1 lg:self-start'
              }`}
            >
              {showFilters && (
                <ProjectHostingFilters options={filters} active={filter} onChange={setFilter} />
              )}
              {showServerCta && (
                <div className="rounded-2xl border border-border/50 bg-card p-5 shadow-xs">
                  <Server className="mb-3 h-5 w-5 text-muted-foreground" />
                  <h2 className="font-medium text-foreground text-sm">Deploy to a server</h2>
                  <p className="mt-1 text-muted-foreground text-sm leading-relaxed">
                    Connect a server over SSH to run production workloads outside the control plane.
                  </p>
                  <Button asChild variant="secondary" size="sm" className="mt-3">
                    <Link to="/servers/new">
                      <Plus className="h-4 w-4" />
                      Add server
                    </Link>
                  </Button>
                </div>
              )}
            </aside>
          )}
        </div>
      )}
    </div>
  );
}
