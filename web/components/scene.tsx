import { Badge, Box, Canvas, Draw, Move, type SceneProps, Text, Traveller, View } from '@/components/scene-kit';

const stages = [
  { name: 'Checkout', time: '4.2s', kind: 'good' },
  { name: 'Build', time: '1m 13s', kind: 'good' },
  { name: 'Test', time: '2m 8s', kind: 'bad' },
  { name: 'Deploy', time: 'never ran', kind: 'idle' },
] as const;
const builds = [
  { number: 213, kind: 'good' },
  { number: 214, kind: 'bad' },
  { number: 215, kind: 'good' },
] as const;
const belt = 'M40 180H440';

/** A pipeline runs until it breaks, builds roll in, a new one joins the queue. */
export function Scene({ session, step, done }: SceneProps) {
  const ran = session === 0 && step >= 1;
  return (
    <Canvas>
      <View on={session === 0}>
        <Text x={20} y={34} size={18} bold>
          Build 214
        </Text>
        <path d="M66 120H414" stroke="var(--line)" strokeWidth="5" strokeLinecap="round" />
        <Draw d="M66 120H298" on={ran} width={5} color="accent" time={1200} />
        {stages.map(({ name, time, kind }, index) => (
          <g key={name} transform={`translate(${66 + index * 116} 120)`}>
            <Badge kind="idle" r={24} />
            <Move scale={ran ? 1 : 0.4} show={ran && kind !== 'idle'} delay={index * 420}>
              <Badge kind={kind} r={24} />
            </Move>
            <Text y={54} size={15} anchor="middle" bold={kind === 'bad'}>
              {name}
            </Text>
            <Move show={ran} delay={index * 420}>
              <Text y={74} size={13} anchor="middle" color="soft">
                {time}
              </Text>
            </Move>
          </g>
        ))}
        <Move y={session === 0 && step >= 2 ? 0 : 30} show={session === 0 && step >= 2}>
          <path d="M298 206v24" stroke="var(--bad)" strokeWidth="2" />
          <Box x={90} y={230} w={370} h={104} r={14} stroke="bad" />
          <Text x={112} y={262} color="soft">
            The cart applies a coupon
          </Text>
          <Text x={112} y={304} size={24} bold>
            1999
          </Text>
          <Text x={174} y={303} color="soft">
            expected
          </Text>
          <Text x={284} y={304} size={24} color="bad" bold>
            2000
          </Text>
          <Text x={350} y={303} color="soft">
            got
          </Text>
        </Move>
      </View>

      <View on={session === 1}>
        <path d="M20 226H460" stroke="var(--line)" strokeWidth="3" strokeLinecap="round" />
        {builds.map(({ number, kind }, index) => {
          const on = session === 1 && step >= 1;
          return (
            <Move
              key={number}
              x={on ? 96 + index * 144 : -60}
              y={index === 2 && session === 1 && done ? 164 : 172}
              scale={index === 2 && session === 1 && done ? 1.18 : 1}
              show={on}
              delay={done ? 0 : (2 - index) * 220}
            >
              <Badge kind={kind} r={46} />
              <Text y={92} size={17} anchor="middle" bold={index === 2}>
                {number}
              </Text>
            </Move>
          );
        })}
      </View>

      <View on={session === 2}>
        <Draw d={belt} on={session === 2} color="line" width={5} />
        <Traveller path="M40 180H232" on={session === 2 && step >= 1} r={9} time={1500} />
        <g transform="translate(20 134)">
          <Box w={112} h={92} r={14} />
          <Text x={56} y={52} size={16} anchor="middle" bold>
            checkout
          </Text>
        </g>
        <g transform="translate(184 134)">
          <Box w={112} h={92} r={14} fill="none" stroke="brand" dashed />
          <Text x={56} y={-14} anchor="middle" color="soft">
            Queue
          </Text>
          <Move scale={session === 2 && step >= 1 ? 1 : 0.7} show={session === 2 && step >= 1} delay={500}>
            <Box x={12} y={12} w={88} h={68} r={10} fill="accent" />
            <text x="56" y="52" fontSize="16" fontWeight="600" textAnchor="middle" fill="#17191c">
              881
            </text>
          </Move>
        </g>
        <g transform="translate(348 134)">
          <Box w={112} h={92} r={14} />
          <Text x={56} y={52} size={16} anchor="middle" color="soft">
            staging
          </Text>
        </g>
      </View>
    </Canvas>
  );
}
