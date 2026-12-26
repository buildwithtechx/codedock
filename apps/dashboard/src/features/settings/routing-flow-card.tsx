import { ArrowRight, Globe, Lock, Server, ShieldCheck } from 'lucide-react';

export function RoutingFlowCard() {
  return (
    <section
      aria-label="Traffic and TLS routing path"
      className="overflow-hidden rounded-2xl border border-border/60 bg-card"
    >
      <div className="flex flex-wrap items-center justify-between gap-3 border-border/60 border-b bg-muted/25 px-5 py-3.5">
        <div className="flex items-center gap-2">
          <ShieldCheck className="size-4 text-emerald-500" />
          <h2 className="font-medium text-foreground text-sm">Edge Routing & TLS Flow</h2>
        </div>
        <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-0.5 font-medium text-emerald-600 text-xs dark:text-emerald-400">
          <span className="size-1.5 rounded-full bg-emerald-500" />
          Automatic HTTPS (Traefik)
        </span>
      </div>

      <div className="flex flex-col items-stretch justify-between gap-3 px-5 py-5 sm:flex-row sm:items-center">
        <div className="flex flex-1 items-center gap-3 rounded-xl border border-border/50 bg-muted/20 px-4 py-3">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-background ring-1 ring-border/60">
            <Globe className="size-4 text-foreground" />
          </span>
          <div className="min-w-0">
            <p className="font-medium text-foreground text-sm">Browser / Client</p>
            <p className="truncate text-muted-foreground text-xs">HTTPS · Port 443</p>
          </div>
        </div>

        <div className="flex items-center justify-center gap-1.5 text-emerald-500 sm:flex-col sm:gap-1">
          <Lock className="size-3.5" aria-hidden="true" />
          <ArrowRight className="size-4 rotate-90 text-muted-foreground/60 sm:rotate-0" />
          <span className="text-[10px] text-muted-foreground uppercase tracking-wider">TLS</span>
        </div>

        <div className="flex flex-1 items-center gap-3 rounded-xl border border-primary/25 bg-primary/[0.04] px-4 py-3">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-background ring-1 ring-primary/30">
            <ShieldCheck className="size-4 text-primary" />
          </span>
          <div className="min-w-0">
            <p className="font-medium text-foreground text-sm">Traefik Edge Proxy</p>
            <p className="truncate text-muted-foreground text-xs">ACME certs · Error pages</p>
          </div>
        </div>

        <div className="flex items-center justify-center gap-1.5 text-muted-foreground sm:flex-col sm:gap-1">
          <Lock className="size-3.5 text-muted-foreground/70" aria-hidden="true" />
          <ArrowRight className="size-4 rotate-90 text-muted-foreground/60 sm:rotate-0" />
          <span className="text-[10px] text-muted-foreground uppercase tracking-wider">Net</span>
        </div>

        <div className="flex flex-1 items-center gap-3 rounded-xl border border-border/50 bg-muted/20 px-4 py-3">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-background ring-1 ring-border/60">
            <Server className="size-4 text-foreground" />
          </span>
          <div className="min-w-0">
            <p className="font-medium text-foreground text-sm">App Containers</p>
            <p className="truncate text-muted-foreground text-xs">Isolated Docker network</p>
          </div>
        </div>
      </div>
    </section>
  );
}
