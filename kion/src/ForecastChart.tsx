import type { Slot } from './api';
import { wibHour } from './format';

interface Props {
	slots: Slot[];
	/** "avg", or the code of one point. */
	show: string;
}

const W = 340;
const LEFT = 30;
const RIGHT = 6;
const TEMP_TOP = 8;
const TEMP_H = 80;
const RAIN_TOP = 104;
const RAIN_H = 28;
const MIN_RAIN = 5;

interface Value {
	t: number | null;
	r: number | null;
}

/** The temperature and rain a slot shows for the chosen view. */
function valueOf(s: Slot, show: string): Value {
	if (show === 'avg') {
		return { t: s.temp_c, r: s.rain_mm };
	}
	const p = s.points.find((x) => x.code === show);
	return { t: p?.temp_c ?? null, r: p?.rain_mm ?? null };
}

function range(values: Value[]): [number, number] {
	const ts = values.map((v) => v.t).filter((t) => t !== null);
	if (ts.length === 0) {
		return [0, 1];
	}
	const lo = Math.floor(Math.min(...ts));
	const hi = Math.ceil(Math.max(...ts));
	return [lo, hi === lo ? lo + 1 : hi];
}

/** Maps a slot time to x, and a temperature to y. */
function scales(slots: Slot[], lo: number, hi: number) {
	const t0 = new Date(slots[0].time).getTime();
	const span = new Date(slots[slots.length - 1].time).getTime() - t0;
	const x = (iso: string) => LEFT + (span === 0 ? 0
		: ((new Date(iso).getTime() - t0) / span)
			* (W - LEFT - RIGHT));
	const y = (t: number) =>
		TEMP_TOP + (1 - (t - lo) / (hi - lo)) * TEMP_H;
	return { x, y };
}

/** Temperature as a line, rain as bars, midnights as dashes. */
export default function ForecastChart({ slots, show }: Props) {
	if (slots.length === 0) {
		return null;
	}
	const values = slots.map((s) => valueOf(s, show));
	const [lo, hi] = range(values);
	const { x, y } = scales(slots, lo, hi);
	const peak = Math.max(MIN_RAIN, ...values.map((v) => v.r ?? 0));
	const line = slots
		.map((s, i) => [s, values[i].t] as const)
		.filter(([, t]) => t !== null)
		.map(([s, t]) => `${x(s.time)},${y(t as number)}`)
		.join(' ');

	return (
		<svg
			viewBox={`0 0 ${W} 152`}
			role="img"
			aria-label="Grafik suhu dan hujan"
			className="w-full"
		>
			<text x="0" y={TEMP_TOP + 4} className="fill-slate-500
				text-[10px]">{hi}°</text>
			<text x="0" y={TEMP_TOP + TEMP_H} className="fill-slate-500
				text-[10px]">{lo}°</text>
			{slots.map((s) => wibHour(s.time) === 0 && (
				<line key={s.time} x1={x(s.time)} x2={x(s.time)}
					y1={TEMP_TOP} y2={RAIN_TOP + RAIN_H}
					className="stroke-slate-300"
					strokeDasharray="3 3" />
			))}
			{slots.map((s, i) => values[i].r !== null && (
				<rect key={s.time} x={x(s.time) - 3}
					width="6" rx="1"
					y={RAIN_TOP + RAIN_H
						- (values[i].r as number / peak) * RAIN_H}
					height={(values[i].r as number / peak) * RAIN_H}
					className="fill-sky-400" />
			))}
			<polyline points={line} fill="none" strokeWidth="2"
				className="stroke-cyan-700" />
			<text x={LEFT} y="149" className="fill-slate-500
				text-[10px]">hujan hingga {peak} mm per slot</text>
		</svg>
	);
}
