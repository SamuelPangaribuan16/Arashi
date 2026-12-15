import type { CityItem, ProvinceItem } from './api';
import { fmt } from './format';
import Ranked from './Ranked';
import type { Row } from './Ranked';

interface ProvinceListProps {
	items: ProvinceItem[];
	onPick: (_code: string) => void;
}

/** All provinces, for the national view. */
export function ProvinceList({ items, onPick }: ProvinceListProps) {
	const rows: Row[] = items.map((p) => ({
		code: p.code,
		name: p.name,
		sub: `rata-rata ${p.cities} kota/kabupaten`,
		temp: p.temp_c,
	}));
	return <Ranked rows={rows} onPick={onPick} />;
}

export function Metric({ label, value }: Record<string, string>) {
	return (
		<div className="rounded-xl bg-slate-50 p-2.5">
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
		<div className="border-b border-slate-100 p-4 sm:p-5">
			<h2 className="text-xl font-bold">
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
	const rows: Row[] = items.map((c) => ({
		code: c.code,
		name: c.name,
		sub: sourceOf(c),
		temp: c.temp_c,
		note: c.condition,
	}));
	return <Ranked rows={rows} onPick={onPick} />;
}
