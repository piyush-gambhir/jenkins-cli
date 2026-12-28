import { Check, X } from 'lucide-react';
import { cn } from '@/lib/utils';

const stages = [
  { name: 'Checkout', time: '4.2s', state: 'passed' },
  { name: 'Build', time: '1m 13s', state: 'passed' },
  { name: 'Test', time: '2m 8s', state: 'failed' },
  { name: 'Deploy to staging', time: 'Not executed', state: 'waiting' },
] as const;

const builds = [
  { number: 213, passed: true },
  { number: 214, passed: false },
  { number: 215, passed: true },
];

/** What each request found: where build 214 stopped, the builds around it, and a new one in the queue. */
export function Scene({ session }: { session: number }) {
  return (
    <div className="@container h-full">
      {[<Pipeline key="pipeline" />, <Builds key="builds" />, <Queued key="queued" />][session]}
    </div>
  );
}

function Title({ children, note }: { children: string; note: string }) {
  return (
    <p className="mb-3 flex justify-between px-1 text-sm text-soft">
      <span>{children}</span>
      <span>{note}</span>
    </p>
  );
}

function Mark({ state, className }: { state: 'passed' | 'failed' | 'waiting'; className?: string }) {
  const Icon = { passed: Check, failed: X, waiting: null }[state];

  return (
    <span
      className={cn(
        'grid size-8 shrink-0 place-items-center rounded-full',
        { passed: 'bg-ink text-page', failed: 'bg-accent text-on-accent', waiting: 'bg-lift' }[state],
        className,
      )}
    >
      {Icon ? <Icon className="size-1/2" strokeWidth={3} /> : null}
    </span>
  );
}

function Pipeline() {
  return (
    <div className="flex h-full flex-col">
      <Title note="Failed after 3m 26s">Build 214</Title>
      <ol className="grid flex-1 gap-1.5">
        {stages.map(({ name, time, state }) => (
          <li
            key={name}
            className={cn(
              'flex items-center gap-3 rounded-lg bg-page px-3 py-2.5',
              state === 'waiting' && 'text-soft',
            )}
          >
            <Mark state={state} />
            <span className="flex-1 font-medium leading-tight">{name}</span>
            <span className="text-sm text-soft">{time}</span>
          </li>
        ))}
      </ol>
      <div className="mt-1.5 rounded-lg bg-accent p-3 text-on-accent">
        <h5 className="font-semibold">Cart applies a coupon</h5>
        <p className="mt-1 flex flex-wrap gap-x-6 text-sm">
          <span>
            Expected <strong className="text-lg">1999</strong>
          </span>
          <span>
            Got <strong className="text-lg">2000</strong>
          </span>
        </p>
      </div>
    </div>
  );
}

function Builds() {
  return (
    <div className="flex h-full flex-col">
      <Title note="Last 3 builds">checkout</Title>
      <ol className="grid flex-1 gap-2 @sm:grid-cols-3">
        {builds.map(({ number, passed }) => (
          <li
            key={number}
            className={cn(
              'flex items-center gap-4 rounded-lg p-4 @sm:flex-col @sm:justify-center @sm:text-center',
              number === 215 ? 'bg-accent text-on-accent' : 'bg-page',
            )}
          >
            <Mark
              state={passed ? 'passed' : 'failed'}
              className={cn('size-12 @sm:size-16', number === 215 && 'bg-on-accent text-accent')}
            />
            <span>
              <span className="block text-2xl font-semibold tracking-[-0.03em] @sm:text-3xl">
                #{number}
              </span>
              <span className={cn('text-sm', number !== 215 && 'text-soft')}>
                {passed ? 'Success' : 'Failure'}
              </span>
            </span>
          </li>
        ))}
      </ol>
    </div>
  );
}

function Queued() {
  return (
    <div className="flex h-full flex-col">
      <Title note="Build triggered">checkout</Title>
      <dl className="grid flex-1 content-stretch gap-2">
        <div className="flex items-center justify-between rounded-lg bg-page px-4 py-3">
          <dt className="font-mono text-sm text-soft">ENV</dt>
          <dd className="text-xl font-semibold tracking-[-0.02em]">staging</dd>
        </div>
        <div className="grid content-center rounded-lg bg-accent px-4 py-6 text-on-accent">
          <dt className="font-medium">Queue item</dt>
          <dd className="text-[4rem] font-semibold leading-none tracking-[-0.05em] @sm:text-[5.5rem]">
            881
          </dd>
        </div>
      </dl>
    </div>
  );
}
