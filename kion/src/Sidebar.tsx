import { Link } from 'react-router-dom';
import type { CityItem, ProvinceItem } from './api';
import { tempColor } from './geo';
import { fmt, wib } from './format';

const ROW =
	'flex w-full items-center justify-between px-3 py-2 text-left';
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
		<ul className="divide-y divide-slate-200">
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

function Metric({ label, value }: Record<string, string>) {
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
				<>
					<p className="mt-3 text-5xl font-bold">
						{p.temp_c?.toFixed(1) ?? '–'}
						<sup className="text-xl font-semibold">°C</sup>
					</p>
					<p className="text-xs text-slate-500">
						rata-rata dari {p.cities} kota/kabupaten
					</p>
					<div className="mt-3 grid grid-cols-3 gap-2">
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
				</>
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

function Detail({ city }: { city: CityItem }) {
	return (
		<div className="bg-slate-50 px-3 py-2 text-sm text-slate-700">
			<p className="font-medium">{city.condition || '–'}</p>
			<p>Kelembapan {fmt(city.humidity, '%')}</p>
			<p>Angin {fmt(city.wind_ms, 'm/s')}</p>
			<p>Hujan {fmt(city.rain_mm, 'mm')}</p>
			{city.village && (
				<p className="mt-1 text-xs text-slate-500">
					Prakiraan untuk desa/kelurahan {city.village},
					bukan seluruh wilayah.
				</p>
			)}
			<p className="text-xs text-slate-500">
				Prakiraan untuk {wib(city.observed_at)}
			</p>
		</div>
	);
}

interface CityListProps {
	items: CityItem[];
	selected: string | null;
	onPick: (_code: string) => void;
}

/** Cities of one province; the selected one shows its details. */
export function CityList({ items, selected, onPick }: CityListProps) {
	return (
		<ul className="divide-y divide-slate-200">
			{byName(items).map((c) => (
				<li key={c.code}>
					<button
						className={ROW}
						onClick={() => onPick(c.code)}
					>
						<span>
							<span className="block">{c.name}</span>
							<span className={PLACE}>
								{placeOf(c)}
							</span>
						</span>
						<Chip temp={c.temp_c} />
					</button>
					{c.code === selected && <Detail city={c} />}
				</li>
			))}
		</ul>
	);
}
