import {
  ACCENT,
  BAD,
  Command,
  Cross,
  FOG,
  GOOD,
  INK,
  Line,
  NIGHT,
  PANEL,
  PAPER,
  R,
  SOFT,
  SUN,
  Sheet,
  T,
  Tick,
} from '@/components/card-kit';

const log = [
  ['$ npm test', '#ffffff'],
  ['PASS  cart adds an item', '#79d99b'],
  ['PASS  cart removes an item', '#79d99b'],
  ['PASS  cart keeps its total', '#79d99b'],
  ['FAIL  cart applies a coupon', '#ff8a73'],
  ['  expected 1999', FOG],
  ['  got      2000', FOG],
  ['Tests: 1 failed, 148 passed', '#ffffff'],
  ['Build step failed', '#ff8a73'],
  ['Finished: FAILURE', '#ff8a73'],
];
const builds = [
  { n: 215, ok: true, time: '5m 36s' },
  { n: 214, ok: false, time: '3m 26s' },
  { n: 213, ok: true, time: '5m 41s' },
  { n: 212, ok: true, time: '5m 37s' },
  { n: 211, ok: null, time: '5m 52s' },
];
const stages = [
  { name: 'Checkout', time: '4.2s', state: 'good' },
  { name: 'Build', time: '1m 13s', state: 'good' },
  { name: 'Test', time: '2m 8s', state: 'bad' },
  { name: 'Deploy', time: 'Never ran', state: 'idle' },
];
const tone = { good: GOOD, bad: BAD, idle: '#d3d5da' } as Record<string, string>;

/** A morning of builds. */
export const cards = [
  <Sheet key="log" fill="#14151a">
    <T y={30} size={14} weight={600} fill="#ffffff">
      checkout #214
    </T>
    {log.map(([text, color], index) => (
      <T key={index} y={54 + index * 16.5} size={7.8} mono fill={color}>
        {text}
      </T>
    ))}
    <Command fill={FOG}>jenkins build log checkout 214</Command>
  </Sheet>,
  <Sheet key="history">
    <T y={30} size={14} weight={600}>
      Build history
    </T>
    {builds.map(({ n, ok, time }, index) => {
      const y = 58 + index * 34;
      return (
        <g key={n}>
          <circle cx="28" cy={y} r="12" style={{ fill: ok ? GOOD : ok === null ? SUN : BAD }} />
          {ok ? <Tick x={28} y={y} s={1.1} /> : ok === null ? <R x={26.7} y={y - 5} w={2.6} h={10} r={1.3} fill={INK} /> : <Cross x={28} y={y} s={1.1} />}
          <T x={49} y={y + 5} size={14} weight={600}>
            {`#${n}`}
          </T>
          <T x={98} y={y + 4} size={9} fill={SOFT}>
            {time}
          </T>
        </g>
      );
    })}
    <Command>jenkins build list checkout</Command>
  </Sheet>,
  <Sheet key="failed" fill={BAD}>
    <T y={32} size={13} weight={600} fill="#ffffff">
      1 test failed
    </T>
    <T y={62} size={20} weight={600} fill="#ffffff">
      <tspan x={16}>Cart applies</tspan>
      <tspan x={16} dy={22}>
        a coupon
      </tspan>
    </T>
    <R x={12} y={106} w={176} h={50} r={10} fill="#ffffff" />
    <T x={24} y={136} size={10} weight={500} fill={SOFT}>
      Expected
    </T>
    <T x={176} y={141} size={28} weight={600} end>
      1999
    </T>
    <R x={12} y={162} w={176} h={50} r={10} fill={INK} />
    <T x={24} y={192} size={10} weight={500} fill={FOG}>
      Got
    </T>
    <T x={176} y={197} size={28} weight={600} fill="#ffffff" end>
      2000
    </T>
    <Command fill="#ffffff">jenkins build test-report checkout</Command>
  </Sheet>,
  <Sheet key="stages" fill={PAPER}>
    <T y={30} size={14} weight={600}>
      Pipeline
    </T>
    <Line d="M32 62V146" color={GOOD} width={5} />
    <Line d="M32 146V188" color="#d3d5da" width={5} />
    {stages.map(({ name, time, state }, index) => (
      <g key={name}>
        <circle cx="32" cy={62 + index * 42} r="14" style={{ fill: tone[state] }} />
        {state === 'good' ? <Tick x={32} y={62 + index * 42} s={1.2} /> : null}
        {state === 'bad' ? <Cross x={32} y={62 + index * 42} s={1.2} /> : null}
        <T x={56} y={61 + index * 42} size={12} weight={600}>
          {name}
        </T>
        <T x={56} y={73 + index * 42} size={8.5} fill={SOFT}>
          {time}
        </T>
      </g>
    ))}
    <Command>jenkins build stages checkout 214</Command>
  </Sheet>,
  <Sheet key="passed" fill="#46c57c">
    <T y={32} size={13} weight={600}>
      checkout is passing
    </T>
    <T x={11} y={104} size={76} weight={600}>
      #215
    </T>
    <R x={12} y={126} w={176} h={86} r={12} fill={INK} />
    <circle cx="42" cy="169" r="18" style={{ fill: '#46c57c' }} />
    <Tick x={42} y={169} s={2} color={INK} />
    <T x={72} y={166} size={14} weight={600} fill="#ffffff">
      149 passed
    </T>
    <T x={72} y={180} size={9} fill={FOG}>
      in 5m 36s
    </T>
    <Command fill={INK}>jenkins build get checkout 215</Command>
  </Sheet>,
  <Sheet key="machines" fill={NIGHT}>
    <T y={30} size={14} weight={600} fill="#ffffff">
      Build machines
    </T>
    {[
      { name: 'linux-builder', work: 'checkout #216', load: 0.7 },
      { name: 'arm-builder', work: 'search #88', load: 0.35 },
      { name: 'mac-builder', work: 'Idle', load: 0 },
    ].map(({ name, work, load }, index) => (
      <g key={name}>
        <R x={10} y={44 + index * 56} w={180} h={50} r={8} fill={PANEL} />
        <circle cx="22" cy={58 + index * 56} r="3.5" style={{ fill: load ? '#46c57c' : FOG }} />
        <T x={31} y={61.5 + index * 56} size={10} weight={600} fill="#ffffff">
          {name}
        </T>
        <T x={20} y={76 + index * 56} size={8} fill={FOG}>
          {work}
        </T>
        <R x={20} y={82 + index * 56} w={160} h={5} r={2.5} fill="#444852" />
        {load ? <R x={20} y={82 + index * 56} w={160 * load} h={5} r={2.5} fill={ACCENT} /> : null}
      </g>
    ))}
    <Command fill={FOG}>jenkins node list</Command>
  </Sheet>,
];
