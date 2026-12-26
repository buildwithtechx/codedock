import { Link } from '@tanstack/react-router';
import { ChevronRight, FolderKanban, LayoutGrid, Server } from 'lucide-react';
import { useInstalledApps } from '#/hooks/use-apps';
import { useListServers } from '#/hooks/use-servers';
import type { CanvasSummary } from '#/interfaces/projects';

interface QuickJumpItem {
  id: string;
  title: string;
  subtitle: string;
  to: string;
  params?: Record<string, string>;
}

function QuickJumpColumn({
  title,
  href,
  icon: Icon,
  items,
  emptyText,
}: {
  title: string;
  href: string;
  icon: typeof FolderKanban;
  items: QuickJumpItem[];
  emptyText: string;
}) {
  return (
    <div className="min-w-0">
      <Link
        to={href as never}
        className="mb-2 inline-flex items-center gap-1.5 font-medium text-foreground text-sm transition-colors hover:text-primary"
      >
        <Icon className="size-3.5 text-muted-foreground" />
        <span>{title}</span>
        <ChevronRight className="size-3.5 text-muted-foreground/70" />
      </Link>

      <div className="divide-y divide-border/50 border-border/50 border-t">
        {items.length === 0 ? (
          <p className="py-3 text-muted-foreground text-xs">{emptyText}</p>
        ) : (
          items.slice(0, 4).map((item) => (
            <Link
              key={item.id}
              to={item.to as never}
              params={item.params as never}
              className="group flex items-center justify-between gap-2 py-2.5 transition-colors hover:text-primary"
            >
              <div className="min-w-0">
                <p className="truncate font-medium text-[13px] text-foreground group-hover:text-primary">
                  {item.title}
                </p>
                <p className="truncate text-muted-foreground text-xs">{item.subtitle}</p>
              </div>
              <ChevronRight className="size-3.5 shrink-0 text-muted-foreground/45 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground" />
            </Link>
          ))
        )}
      </div>
    </div>
  );
}

export function HomeQuickJump({ projects }: { projects: CanvasSummary[] }) {
  const { data: apps = [] } = useInstalledApps();
  const { data: servers = [] } = useListServers();

  const projectItems: QuickJumpItem[] = projects.map((p) => ({
    id: p.id,
    title: p.name,
    subtitle: `${p.onlineServices}/${p.totalServices} online`,
    to: '/projects/$projectId',
    params: { projectId: p.id },
  }));

  const appItems: QuickJumpItem[] = apps.map((a) => ({
    id: a.id,
    title: a.name,
    subtitle: a.domain || a.branch || 'App',
    to: '/apps',
  }));

  const serverItems: QuickJumpItem[] = servers.map((s) => ({
    id: s.id,
    title: s.name,
    subtitle: s.isLocal ? 'Local node' : s.ipAddress || 'Remote server',
    to: '/servers/$serverId',
    params: { serverId: s.id },
  }));

  return (
    <section aria-label="Quick jump" className="grid grid-cols-1 gap-6 md:grid-cols-3">
      <QuickJumpColumn
        title="Projects"
        href="/projects"
        icon={FolderKanban}
        items={projectItems}
        emptyText="No projects yet."
      />
      <QuickJumpColumn
        title="Apps"
        href="/apps"
        icon={LayoutGrid}
        items={appItems}
        emptyText="No apps installed yet."
      />
      <QuickJumpColumn
        title="Servers"
        href="/servers"
        icon={Server}
        items={serverItems}
        emptyText="No servers connected."
      />
    </section>
  );
}
