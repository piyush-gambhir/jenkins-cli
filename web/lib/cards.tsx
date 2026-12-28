import {
  ACCENT,
  BAD,
  type CardData,
  DEEP,
  FOG,
  GOOD,
  HIGHLIGHT,
  INK,
  Line,
  R,
  SOFT,
  T,
  Tick,
} from '@/components/card-kit';

const MINT = '#5fd394';
const IDLE = '#d3d6db';

const stages = [
  ['Checkout', '4.2s', GOOD],
  ['Build', '1m 13s', GOOD],
  ['Test', '2m 8s', BAD],
  ['Deploy to staging', 'Not executed', IDLE],
] as const;

const log = [
  '+ npm test',
  'PASS  cart adds an item',
  'PASS  cart removes an item',
  'PASS  cart keeps its total',
];

/** Oldest first: the build, how long it ran in seconds, and how it ended. */
const builds = [
  [210, 339, INK],
  [211, 352, HIGHLIGHT],
  [212, 337, INK],
  [213, 341, INK],
  [214, 206, BAD],
  [215, 336, INK],
] as const;

function Cross({ x, y, s = 1 }: { x: number; y: number; s?: number }) {
  return (
    <Line
      d={`M${x - 4 * s} ${y - 4 * s}l${8 * s} ${8 * s}m0-${8 * s}l-${8 * s} ${8 * s}`}
      width={2.4 * s}
      color="#ffffff"
    />
  );
}

/** The checkout job, from a broken build to the next deployment. Same facts as demo.json. */
export const cards: CardData[] = [
  {
    command: 'jenkins build stages checkout 214',
    fill: '#ffffff',
    face: (
      <>
        <T y={36} size={20} weight={650}>
          Build 214
        </T>
        <T x={184} y={36} size={11.5} fill={SOFT} end>
          3m 26s
        </T>
        <Line d="M30 68V144" color={GOOD} width={5} />
        <Line d="M30 150V188" color={IDLE} width={5} />
        {stages.map(([name, time, color], index) => (
          <g key={name}>
            <circle cx="30" cy={68 + index * 40} r="14" style={{ fill: color }} />
            {color === GOOD ? <Tick x={30} y={68 + index * 40} s={1.2} /> : null}
            {color === BAD ? <Cross x={30} y={68 + index * 40} s={1.2} /> : null}
            <T x={54} y={66 + index * 40} size={13.5} weight={600}>
              {name}
            </T>
            <T x={54} y={80 + index * 40} size={11} fill={SOFT}>
              {time}
            </T>
          </g>
        ))}
      </>
    ),
  },
  {
    command: 'jenkins build test-report checkout 214',
    fill: HIGHLIGHT,
    face: (
      <>
        <T y={32} size={12} weight={600}>
          1 of 149 tests failed
        </T>
        <T y={61} size={22} weight={650}>
          <tspan x={16}>Cart applies</tspan>
          <tspan x={16} dy={23}>
            a coupon
          </tspan>
        </T>
        <R x={12} y={102} w={176} h={50} r={10} fill="#ffffff" />
        <T x={26} y={131} size={12} fill={SOFT}>
          Expected
        </T>
        <T x={174} y={137} size={30} weight={650} end>
          1999
        </T>
        <R x={12} y={158} w={176} h={50} r={10} fill={INK} />
        <T x={26} y={187} size={12} fill={FOG}>
          Got
        </T>
        <T x={174} y={193} size={30} weight={650} fill="#ffffff" end>
          2000
        </T>
      </>
    ),
  },
  {
    command: 'jenkins build log checkout 214',
    fill: DEEP,
    dark: true,
    face: (
      <>
        <T y={36} size={20} weight={650} fill="#ffffff">
          The log
        </T>
        <g style={{ fontFamily: 'var(--font-mono)' }}>
          {log.map((line, index) => (
            <T key={line} y={62 + index * 17} size={9.6} fill={index ? FOG : '#ffffff'}>
              {line}
            </T>
          ))}
          <R x={8} y={125} w={184} h={42} r={8} fill={BAD} />
          <T y={143} size={9.6} weight={600} fill="#ffffff">
            FAIL  cart applies a coupon:
          </T>
          <T y={157} size={9.6} weight={600} fill="#ffffff">
            expected 1999, got 2000
          </T>
          <T y={186} size={9.6} fill="#ffffff">
            Tests: 1 failed, 148 passed
          </T>
          <T y={203} size={9.6} fill="#ffffff">
            Finished: FAILURE
          </T>
        </g>
      </>
    ),
  },
  {
    command: 'jenkins build list checkout --limit 6',
    fill: MINT,
    face: (
      <>
        <T y={32} size={12} weight={600}>
          Success in 5m 36s
        </T>
        <T x={11} y={96} size={74} weight={650}>
          #215
        </T>
        {builds.map(([number, seconds, color], index) => {
          const x = 14 + index * 29.4;
          const height = (seconds / 352) * 74;
          return (
            <g key={number}>
              <R x={x} y={190 - height} w={25} h={height} r={5} fill={color} />
              {color === BAD ? <Cross x={x + 12.5} y={190 - height + 13} s={0.9} /> : null}
              {color === INK ? <Tick x={x + 12.5} y={190 - height + 13} s={0.9} /> : null}
              {color === HIGHLIGHT ? (
                <Line d={`M${x + 12.5} ${190 - height + 8}v6m0 4.5v.01`} width={2.4} />
              ) : null}
              <T x={x + 21.5} y={205} size={10.5} weight={600} end>
                {number}
              </T>
            </g>
          );
        })}
      </>
    ),
  },
  {
    command: 'jenkins job build checkout --param ENV=staging',
    fill: ACCENT,
    face: (
      <>
        <T y={36} size={20} weight={650}>
          Build triggered
        </T>
        <circle cx="100" cy="106" r="54" style={{ fill: 'none', stroke: INK, strokeWidth: 3 }} />
        <circle cx="100" cy="106" r="45" style={{ fill: INK }} />
        <path
          d="M89 86.5v39l32-19.5z"
          strokeWidth="6"
          strokeLinejoin="round"
          style={{ fill: HIGHLIGHT, stroke: HIGHLIGHT }}
        />
        <R x={12} y={170} w={85} h={40} r={9} fill="#ffffff" />
        <T x={23} y={186} size={10.5} fill={SOFT}>
          ENV
        </T>
        <T x={23} y={201} size={14} weight={600}>
          staging
        </T>
        <R x={103} y={170} w={85} h={40} r={9} fill={INK} />
        <T x={114} y={186} size={10.5} fill={FOG}>
          Queue item
        </T>
        <T x={114} y={201} size={14} weight={600} fill="#ffffff">
          881
        </T>
      </>
    ),
  },
];
