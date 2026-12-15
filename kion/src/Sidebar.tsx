import { Link } from 'react-router-dom';
import type { CityItem, ProvinceItem } from './api';
import { tempColor } from './geo';
import { fmt } from './format';

const ROW =
	'flex w-full items-center justify-between gap-2 rounded-lg '
	+ 'border border-slate-200 px-3 py-3 text-left hover:bg-slate-50 '
	+ 'sm:py-2';
const GRID = 'grid gap-2 p-3 sm:grid-cols-2';
const CHIP =
	'flex shrink-0 items-center gap-1.5 whitespace-nowrap '
	+ 'text-sm font-medium';

const PLACE = 'block text-xs text-slate-500';

function Chip({ temp }: { temp: number | null }) {
	return (
		<span className={CHIP}>
			<span
				className="h-3 w-3 rounded-full"
				style={{ background: tempColor(temp) }}
			/>
			{fmt(temp, '°C')}
		</span>
	);
}

function byName<T extends { name: string }>(items: T[]): T[] {
	const cmp = (a: T, b: T) => a.name.localeCompare(b.name, 'id');
	return [...items].sort(cmp);
}

interface ProvinceListProps {
	items: ProvinceItem[];
	onPick: (_code: string) => void;
}

/** All provinces, for the national view. */
export function ProvinceList({ items, onPick }: ProvinceListProps) {
	return (
		<ul className={GRID}>
			{byName(items).map((p) => (
				<li key={p.code}>
					<button
						className={ROW}
						onClick={() => onPick(p.code)}
					>
						<span>
							<span className="block">{p.name}</span>
							<span className="text-xs text-slate-500">
								rata-rata {p.cities} kota/kabupaten
							</span>
						</span>
						<Chip temp={p.temp_c} />
					</button>
				</li>
			))}
		</ul>
	);
}

export function Metric({ label, value }: Record<string, string>) {
	return (
		<div className="rounded-lg border border-slate-200 p-2">
			<span className="block text-[11px] text-slate-500">
				{label}
			</span>
			<b className="text-base">{value}</b>
		</div>
	);
}

interface HeadProps {
	code: string;
	province?: ProvinceItem;
}

/** Province name and its average, on top of the city list. */
export function ProvinceHead({ code, province: p }: HeadProps) {
	return (
		<div className="border-b border-slate-200 p-4">
			<Link to="/" className="text-sm text-cyan-700">
				← Seluruh Indonesia
			</Link>
			<h2 className="mt-1 text-xl font-bold">
				{p?.name ?? code}
			</h2>
			{p && (
				<div className="mt-2 flex flex-wrap items-end gap-x-8
					gap-y-3">
					<div>
						<p className="text-5xl font-bold">
							{p.temp_c?.toFixed(1) ?? '–'}
							<sup className="text-xl font-semibold">
								°C
							</sup>
						</p>
						<p className="text-xs text-slate-500">
							rata-rata dari {p.cities} kota/kabupaten
						</p>
					</div>
					<div className="grid min-w-[240px] max-w-md flex-1
						grid-cols-3 gap-2">
						<Metric
							label="Kelembapan"
							value={fmt(p.humidity, '%')}
						/>
						<Metric
							label="Curah hujan"
							value={fmt(p.rain_mm, 'mm')}
						/>
						<Metric
							label="Angin"
							value={fmt(p.wind_ms, 'm/s')}
						/>
					</div>
				</div>
			)}
		</div>
	);
}

/** "Balige I, Kec. Balige": where a city's forecast is taken. */
function placeOf({ village, district }: CityItem): string {
	return [village, district && `Kec. ${district}`]
		.filter(Boolean)
		.join(', ');
}

interface CityListProps {
	items: CityItem[];
	onPick: (_code: string) => void;
}

/** "rata-rata 3 titik", or the one village a city stands for. */
function sourceOf(c: CityItem): string {
	return c.points > 1 ? `rata-rata ${c.points} titik` : placeOf(c);
}

/** Cities of one province; picking one opens its own view. */
export function CityList({ items, onPick }: CityListProps) {
	return (
		<ul className={GRID}>
			{byName(items).map((c) => (
				<li key={c.code}>
					<button
						className={ROW}
						onClick={() => onPick(c.code)}
					>
						<span>
							<span className="block">{c.name}</span>
							<span className={PLACE}>{sourceOf(c)}</span>
						</span>
						<Chip temp={c.temp_c} />
					</button>
				</li>
			))}
		</ul>
	);
}
