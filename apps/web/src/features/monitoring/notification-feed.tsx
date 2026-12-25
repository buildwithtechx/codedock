import { Mail, Webhook } from 'lucide-react';
import { WindowFrame } from '#/components/design/window-frame';
import { useInView } from '#/hooks/use-in-view';
import { useSequence } from '#/hooks/use-sequence';

const notifications = [
  { icon: Webhook, title: 'Deployment failed', detail: 'storefront, build step 3' },
  { icon: Mail, title: 'Backup completed', detail: 'postgres, stored in S3' },
  { icon: Webhook, title: 'Scheduled task finished', detail: 'cleanup, 8 seconds' },
  { icon: Mail, title: 'Deployment succeeded', detail: 'storefront, 9f2c1ab' },
];
const restingSteps = 4;

export function NotificationFeed() {
  const [ref, inView] = useInView<HTMLDivElement>();
  const step = useSequence(notifications.length + restingSteps, 1300, inView);

  return (
    <WindowFrame className="px-6 pt-5 pb-2">
      <div ref={ref}>
        <p className="pb-4 font-[510]">Notifications</p>
        {notifications.map(({ icon: Icon, title, detail }, index) => (
          <div
            key={title}
            className={`ease-glide flex h-[70px] items-center gap-4 border-t border-white/6 transition-[opacity,transform] duration-700 ${step >= index ? '' : 'translate-y-2 opacity-0'}`}
          >
            <span className="text-fog grid size-9 place-items-center rounded-lg bg-white/5">
              <Icon className="size-4" />
            </span>
            <div>
              <p>{title}</p>
              <p className="text-fog text-[13px]">{detail}</p>
            </div>
          </div>
        ))}
      </div>
    </WindowFrame>
  );
}
