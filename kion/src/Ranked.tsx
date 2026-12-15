import { useState } from 'react';
import { tempColor } from './geo';
import { fmt } from './format';

/** One line of a list: a region and its temperature. */
export interface Row {
	code: string;
	name: string;
	sub: string;
	temp: number | null;
	/** A short remark, such as the weather condition. */
	note?: string;
}

type Sort = 'name' | 'hot' | 'cold';

const SORTS: Array<[Sort, string]> = [
	['name', 'Nama'], ['hot', 'Terpanas'], ['cold', 'Terdingin'],
];

const LOW = 20;
const HIGH = 34;

/** How full the bar of a temperature is, from 8% to 100%. */
function fill(temp: number | null): number {
	if (temp === null) {
		return 0;
	}
	return Math.max(0.08, Math.min(1, (temp - LOW) / (HIGH - LOW)));
}

type Cmp = (_a: Row, _b: Row) => number;

function sorted(rows: Row[], by: Sort): Row[] {
	const none = by === 'hot' ? -Infinity : Infinity;
	const num = (r: Row) => r.temp ?? none;
	const order: Record<Sort, Cmp> = {
		name: (a, b) => a.name.localeCompare(b.name, 'id'),
		hot: (a, b) => num(b) - num(a),
		cold: (a, b) => num(a) - num(b),
	};
	return [...rows].sort(order[by]);
}

function Extremes({ rows }: { rows: Row[] }) {
	const known = rows.filter((r) => r.temp !== null);
	if (known.length < 2) {
		return null;
	}
	const by = sorted(known, 'hot');
	const hot = by[0];
	const cold = by[by.length - 1];
	const show = (label: string, r: Row) => (
		`${label}: ${r.name} · ${fmt(r.temp, '°C')}`
	);
	return (
		<div className="flex flex-wrap gap-x-6 gap-y-1 px-4 pt-3
			text-xs text-slate-600">
			<span>{show('Terpanas', hot)}</span>
			<span>{show('Terdingin', cold)}</span>
		</div>
	);
}

const TAB = 'rounded-full border px-3 py-1 text-xs ';
const ON = TAB + 'border-cyan-700 bg-cyan-700 text-white';
const OFF = TAB + 'border-slate-300 text-slate-700 hover:bg-slate-50';

function SortBar(
	{ by, onChange }: { by: Sort; onChange: (_s: Sort) => void },
) {
	return (
		<div
			role="group"
			aria-label="Urutkan"
			className="flex gap-1.5 px-4 py-3"
		>
			{SORTS.map(([key, label]) => (
				<button
					key={key}
					aria-pressed={by === key}
					className={by === key ? ON : OFF}
					onClick={() => onChange(key)}
				>
					{label}
				</button>
			))}
		</div>
	);
}

const ROW =
	'flex w-full items-center gap-3 px-4 py-3 text-left '
	+ 'hover:bg-slate-50 sm:py-2.5';

function Line({ row, onPick }: {
	row: Row; onPick: (_code: string) => void;
}) {
	return (
		<button className={ROW} onClick={() => onPick(row.code)}>
			<span className="min-w-0 flex-1">
				<span className="block">{row.name}</span>
				<span className="block truncate text-xs text-slate-500">
					{row.sub}
				</span>
			</span>
			{row.note && (
				<span className="hidden w-28 truncate text-xs
					text-slate-500 @lg:block">
					{row.note}
				</span>
			)}
			<span
				aria-hidden
				className="hidden h-1.5 w-20 rounded-full bg-slate-100
					@md:block"
			>
				<span
					className="block h-full rounded-full"
					style={{
						width: `${fill(row.temp) * 100}%`,
						background: tempColor(row.temp),
					}}
				/>
			</span>
			<span className="flex w-20 shrink-0 items-center justify-end
				gap-1.5 text-sm font-semibold">
				<span
					aria-hidden
					className="h-2.5 w-2.5 rounded-full @md:hidden"
					style={{ background: tempColor(row.temp) }}
				/>
				{fmt(row.temp, '°C')}
			</span>
		</button>
	);
}

interface Props {
	rows: Row[];
	onPick: (_code: string) => void;
}

/** Regions with a temperature bar; sort by name, heat or cold. */
export default function Ranked({ rows, onPick }: Props) {
	const [by, setBy] = useState<Sort>('name');
	return (
		<div>
			<Extremes rows={rows} />
			<SortBar by={by} onChange={setBy} />
			<ul className="divide-y divide-slate-100 border-t
				border-slate-100">
				{sorted(rows, by).map((r) => (
					<li key={r.code}>
						<Line row={r} onPick={onPick} />
					</li>
				))}
			</ul>
		</div>
	);
}
