import { Check, Copy } from 'lucide-react';
import { useInstallCopy } from '../hooks/use-install-copy';
import { installCommand } from '../lib/product-links';

const hints = {
  idle: 'Run on your Linux server. No manual environment setup.',
  copied: 'Install command copied.',
  failed: 'Clipboard unavailable. Select and copy the command above.',
};

export function InstallCommand({ source }: { source: string }) {
  const { status, copy } = useInstallCopy(source);
  const copied = status === 'copied';
  return (
    <div className="w-full max-w-xl">
      <div className="min-w-0 rounded-[10px] bg-white/3 ring-1 ring-white/8 ring-inset sm:flex sm:items-center sm:gap-3 sm:py-2.5 sm:pr-2.5 sm:pl-4">
        <span aria-hidden="true" className="font-code text-haze hidden text-sm sm:block">
          $
        </span>
        <code className="font-code text-mist block min-w-0 flex-1 overflow-x-auto px-3 py-3.5 text-left text-[11px] leading-5 min-[380px]:text-xs sm:p-0 sm:py-1 sm:text-sm sm:whitespace-nowrap">
          {installCommand}
        </code>
        <button
          type="button"
          onClick={copy}
          aria-label="Copy install command"
          className="text-mist hover:text-snow sm:text-fog flex h-11 w-full shrink-0 items-center justify-center gap-2 border-t border-white/8 text-[13px] transition duration-300 hover:bg-white/8 active:scale-98 sm:size-8 sm:rounded-lg sm:border-0"
        >
          {copied ? (
            <Check className="animate-pop text-live size-4" />
          ) : (
            <Copy className="size-4" />
          )}
          <span className="sm:hidden">{copied ? 'Copied' : 'Copy command'}</span>
        </button>
      </div>
      <p aria-live="polite" className="text-fog mt-2 min-h-5 text-xs">
        {hints[status]}
      </p>
    </div>
  );
}
