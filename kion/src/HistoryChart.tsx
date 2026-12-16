import type { Month } from './api';
import type { Year } from './cycle';

const W = 340;
const LEFT = 36;
const TOP = 8;
const H = 90;
const STEP = (W - LEFT) / 12;
const NAMES = [
	'Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun',
	'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des',
];

type Pick = (_m: Month) => number | null;

interface Props {
	years: Year[];
	label: string;
	unit: string;
	pick: Pick;
	/** Bars from zero for totals; lines for averages. */
	bars?: boolean;
	/** Words to put after a value on hover. */
	note?: (_v: number) => string;
}

type YOf = (_v: number) => number;

const x = (i: number) => LEFT + (i + 0.5) * STEP;

function valueAt(y: Year, i: number, pick: Pick) {
	const m = y.months[i];
	return m ? pick(m) : null;
}

/** Bottom and top of the axis; null when there is nothing. */
function range(p: Props): [number, number] | null {
	const all = p.years.flatMap(
		(y) => NAMES.map((_, i) => valueAt(y, i, p.pick)))
		.filter((v) => v !== null);
	if (all.length === 0) {
		return null;
	}
	const lo = p.bars ? 0 : Math.floor(Math.min(...all));
	return [lo, Math.max(Math.ceil(Math.max(...all)), lo + 1)];
}

/** A line per year; a month without a value breaks it. */
function Lines({ years, pick, y }: Props & { y: YOf }) {
	return years.map((year) => {
		const points = NAMES.map((_, i) => valueAt(year, i, pick));
		const path = points.map((v, i) => {
			if (v === null) {
				return '';
			}
			const move = i === 0 || points[i - 1] === null;
			return `${move ? 'M' : 'L'}${x(i)},${y(v)}`;
		}).join('');
		return (
			<g key={year.year} fill={year.color}>
				<path d={path} fill="none" stroke={year.color}
					strokeWidth="2" />
				{points.map((v, i) => v !== null && (
					<circle key={NAMES[i]} cx={x(i)} cy={y(v)}
						r="2" />
				))}
			</g>
		);
	});
}

/** In each month, one bar per year side by side. */
function Bars({ years, pick, y }: Props & { y: YOf }) {
	const w = (STEP - 4) / years.length;
	return years.map((year, n) => (
		<g key={year.year} fill={year.color}>
			{NAMES.map((name, i) => {
				const v = valueAt(year, i, pick);
				return v !== null && (
					<rect key={name} x={x(i) - STEP / 2 + 2 + n * w}
						y={y(v)} width={w - 0.5}
						height={y(0) - y(v)} />
				);
			})}
		</g>
	));
}

/** Hovering a month lists its value in every year. */
function Hover({ years, pick, unit, note }: Props) {
	const text = (v: number | null) => {
		if (v === null) {
			return '–';
		}
		const tail = note ? ` (${note(v)})` : '';
		return `${v.toFixed(1)} ${unit}${tail}`;
	};
	return NAMES.map((name, i) => (
		<rect key={name} x={x(i) - STEP / 2} y={TOP} width={STEP}
			height={H} fill="transparent">
			<title>
				{[name, ...years.map((year) =>
					`${year.year}: ${text(valueAt(year, i, pick))}`,
				)].join('\n')}
			</title>
		</rect>
	));
}

/** January to December, to compare the same month across years. */
export default function HistoryChart(p: Props) {
	const r = range(p);
	if (!r) {
		return null;
	}
	const [lo, hi] = r;
	const y: YOf = (v) => TOP + (1 - (v - lo) / (hi - lo)) * H;

	return (
		<svg viewBox={`0 0 ${W} 116`} role="img" aria-label={p.label}
			className="w-full">
			{[hi, lo].map((v) => (
				<g key={v}>
					<line x1={LEFT} x2={W} y1={y(v)} y2={y(v)}
						className="stroke-slate-200" />
					<text x="0" y={y(v) + 3}
						className="fill-slate-500 text-[9px]">
						{v} {p.unit}
					</text>
				</g>
			))}
			{p.bars ? <Bars {...p} y={y} /> : <Lines {...p} y={y} />}
			{NAMES.map((name, i) => (
				<text key={name} x={x(i)} y="112" textAnchor="middle"
					className="fill-slate-500 text-[9px]">
					{name}
				</text>
			))}
			<Hover {...p} />
		</svg>
	);
}
