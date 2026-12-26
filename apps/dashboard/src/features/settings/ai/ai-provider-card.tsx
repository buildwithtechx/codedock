import { Avatar, AvatarFallback, AvatarImage } from '@codedock/ui/avatar';
import { Button } from '@codedock/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@codedock/ui/dropdown-menu';
import { Input } from '@codedock/ui/input';
import { Label } from '@codedock/ui/label';
import { Check, CheckCircle2, ChevronDown, Plus, Star } from 'lucide-react';
import { useState } from 'react';
import { PreferenceRow } from '../preference-row';

export type AiProviderItem = {
  id: string;
  name: string;
  models: { id: string; name: string }[];
  icon: string;
  keyField: string;
  modelField: string;
};

const LIGHT_MODE_INVERT_PROVIDERS = new Set(['openai', 'anthropic', 'xai']);

function getProviderIconClass(providerId: string): string {
  if (LIGHT_MODE_INVERT_PROVIDERS.has(providerId)) {
    return 'h-5 w-5 object-contain invert dark:invert-0';
  }
  if (providerId === 'moonshot') {
    return 'h-5 w-5 object-contain invert hue-rotate-180 dark:invert-0 dark:hue-rotate-0';
  }
  return 'h-5 w-5 object-contain';
}

export function AiProviderCard({
  provider,
  currentModel,
  currentKey,
  isDefault,
  isPending,
  onModelChange,
  onKeyChange,
  onSetDefault,
  onSave,
}: {
  provider: AiProviderItem;
  currentModel: string;
  currentKey: string;
  isDefault: boolean;
  isPending: boolean;
  onModelChange: (modelId: string) => void;
  onKeyChange: (key: string) => void;
  onSetDefault: () => void;
  onSave: () => void;
}) {
  const isConfigured = Boolean(currentKey && currentKey.trim().length > 0);
  const activeModel = provider.models.find((m) => m.id === currentModel) || provider.models[0];
  const [isExpanded, setIsExpanded] = useState(isDefault || isConfigured);

  return (
    <div className="rounded-xl border border-border/50 p-4">
      <div className="flex flex-wrap items-center justify-between gap-3.5">
        <div className="flex min-w-0 items-center gap-3.5">
          <Avatar className="size-10 shrink-0 rounded-xl border border-border/50 bg-background/50 p-2">
            <AvatarImage
              src={provider.icon}
              alt={provider.name}
              className={getProviderIconClass(provider.id)}
            />
            <AvatarFallback className="rounded-xl bg-transparent font-semibold text-xs">
              {provider.name.slice(0, 2).toUpperCase()}
            </AvatarFallback>
          </Avatar>
          <div className="min-w-0">
            <p className="font-medium text-foreground text-sm">{provider.name}</p>
            <p className="mt-0.5 text-muted-foreground text-xs">
              {activeModel ? `Model: ${activeModel.name}` : 'Select a model and API key'}
            </p>
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2.5">
          {isConfigured ? (
            <div className="flex items-center gap-1.5">
              <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500/10 px-2.5 py-0.5 font-medium text-[11px] text-emerald-600 dark:text-emerald-400">
                <CheckCircle2 className="size-3" /> Configured
              </span>
              {isDefault && (
                <span className="inline-flex items-center gap-1 rounded-full bg-amber-500/10 px-2.5 py-0.5 font-medium text-[11px] text-amber-600 dark:text-amber-400">
                  <Star className="size-3 fill-amber-500 text-amber-500" /> Default
                </span>
              )}
            </div>
          ) : (
            <span className="inline-flex items-center gap-1 rounded-full bg-muted px-2.5 py-0.5 font-medium text-[11px] text-muted-foreground">
              Not configured
            </span>
          )}
          <Button
            variant="outline"
            size="sm"
            onClick={() => setIsExpanded(!isExpanded)}
            className="shrink-0 gap-1 text-xs"
          >
            <Plus className="size-3.5" />
            {isExpanded ? 'Close' : isConfigured ? 'Edit' : 'Add'}
          </Button>
        </div>
      </div>

      {isExpanded && (
        <div className="mt-4 space-y-4 border-border/40 border-t pt-4">
          <div className="space-y-1.5">
            <Label className="text-xs">Model</Label>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="outline" className="w-full justify-between font-normal text-xs">
                  <span className="truncate">
                    {activeModel ? `${activeModel.name} (${activeModel.id})` : 'Select model'}
                  </span>
                  <ChevronDown className="h-3.5 w-3.5 opacity-60" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="start" className="max-h-60 w-72 overflow-y-auto">
                {provider.models.map((m) => (
                  <DropdownMenuItem
                    key={m.id}
                    onSelect={() => onModelChange(m.id)}
                    className="flex cursor-pointer items-center justify-between py-1.5"
                  >
                    <div className="flex flex-col">
                      <span className="font-medium text-xs">{m.name}</span>
                      <span className="font-mono text-[10px] text-muted-foreground">{m.id}</span>
                    </div>
                    {currentModel === m.id && <Check className="h-3.5 w-3.5 text-emerald-500" />}
                  </DropdownMenuItem>
                ))}
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor={`ai-api-key-${provider.id}`} className="text-xs">
              API Key
            </Label>
            <Input
              id={`ai-api-key-${provider.id}`}
              name={`ai-api-key-${provider.id}`}
              type="password"
              autoComplete="new-password"
              data-1p-ignore="true"
              data-lpignore="true"
              data-bwignore="true"
              data-form-type="other"
              placeholder={`API key for ${provider.name}`}
              value={currentKey}
              onChange={(e) => onKeyChange(e.target.value)}
              className="bg-muted/30 font-mono text-xs"
            />
          </div>

          <PreferenceRow
            title="Default Provider"
            hint={`Set ${provider.name} as the default AI provider across Codedock.`}
            checked={isDefault}
            onChange={onSetDefault}
          />

          <div className="flex justify-end border-border/40 border-t pt-3">
            <Button size="sm" onClick={onSave} disabled={isPending} className="gap-1.5 text-xs">
              <Check className="size-3.5" />
              Save {provider.name}
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
