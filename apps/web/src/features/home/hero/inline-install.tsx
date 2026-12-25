import { useInstallCopy } from '#/hooks/use-install-copy';
import { installCommand } from '#/lib/product-links';

const labels = { idle: 'Copy', copied: 'Copied', failed: 'Select it' };

export function InlineInstall() {
  const { status, copy } = useInstallCopy('hero_section');
  return (
    <div className="text-fog ml-auto hidden items-center gap-3.5 text-[13px] lg:flex">
      <code className="font-code">{installCommand}</code>
      <button
        type="button"
        onClick={copy}
        aria-label="Copy install command"
        className="text-mist ease-spring focus-visible:outline-iris h-7 min-w-[62px] rounded-full bg-white/6 px-3 transition duration-500 hover:scale-105 hover:bg-white/12 focus-visible:outline-2 active:scale-90 active:duration-100"
      >
        <span key={status} className="animate-line-in inline-block" aria-live="polite">
          {labels[status]}
        </span>
      </button>
    </div>
  );
}
