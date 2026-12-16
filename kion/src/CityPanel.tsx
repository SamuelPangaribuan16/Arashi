import { useState } from 'react';
import { isStrongWind } from './category';
import type { CityDetail, Forecast, PointItem } from './api';
import ForecastPanel from './ForecastPanel';
import HistoryPanel from './HistoryPanel';
import { fmt, wib } from './format';
import { tempColor } from './geo';
import { FAR_KM } from './place';
import { Metric } from './Sidebar';

function Mini({ label, value }: Record<string, string>) {
	return (
		<div>
			<dt className="text-slate-500">{label}</dt>
			<dd className="font-medium">{value}</dd>
		</div>
	);
}

function StrongWind({ ms }: { ms: number | null }) {
	return isStrongWind(ms) && (
		<p role="status" className="mt-1 inline-block rounded-full
			bg-amber-300 px-2 py-0.5 text-xs font-semibold
			text-slate-900">
			Angin kencang
		</p>
	);
}

function Point({ p, hit }: { p: PointItem; hit: boolean }) {
	return (
		<li
			className={'rounded-xl border-l-4 p-3 text-sm '
				+ (hit ? 'bg-amber-50' : 'bg-slate-50')}
			style={{ borderLeftColor: tempColor(p.temp_c) }}
		>
			<p className="font-semibold">{p.village || p.code}</p>
			<p className="text-xs text-slate-500">
				{p.district && `Kec. ${p.district}`}
			</p>
			<p className="mt-1">
				<b className="text-lg">{fmt(p.temp_c, '°C')}</b>
				{' · '}{p.condition || '–'}
			</p>
			<dl className="mt-2 grid grid-cols-3 gap-1 text-xs">
				<Mini label="Lembap" value={fmt(p.humidity, '%')} />
				<Mini label="Angin" value={fmt(p.wind_ms, 'm/s')} />
				<Mini label="Hujan" value={fmt(p.rain_mm, 'mm')} />
			</dl>
			<StrongWind ms={p.wind_ms} />
			<p className="text-xs text-slate-500">
				Prakiraan untuk {wib(p.observed_at)}
			</p>
		</li>
	);
}

/** How the page was reached: from a search for a place. */
export interface Found {
	name: string;
	village: string;
	km: number;
	code: string;
}

function FoundNote({ found }: { found: Found }) {
	return (
		<p role="status" className="mt-2 rounded-lg bg-amber-50 p-2
			text-xs text-slate-700">
			Titik prakiraan terdekat dari <b>{found.name}</b>:{' '}
			<b>{found.village}</b>, {found.km.toFixed(1)} km.
			{found.km > FAR_KM && ' Cukup jauh, jadi angkanya mungkin '
				+ 'kurang mewakili tempat itu.'}
		</p>
	);
}

interface Props {
	detail: CityDetail;
	forecast?: Forecast;
	found?: Found;
}

const TABS = { forecast: 'Prakiraan', history: 'Riwayat 3 tahun' };

type Tab = keyof typeof TABS;

function TabBar({ tab, onPick }: {
	tab: Tab;
	onPick: (_t: Tab) => void;
}) {
	return (
		<div role="tablist" className="flex gap-4 border-b
			border-slate-100 px-4 sm:px-5">
			{(Object.keys(TABS) as Tab[]).map((t) => (
				<button
					key={t}
					role="tab"
					aria-selected={t === tab}
					className={'border-b-2 py-2 text-sm font-semibold '
						+ (t === tab
							? 'border-cyan-700 text-cyan-700'
							: 'border-transparent text-slate-500')}
					onClick={() => onPick(t)}
				>
					{TABS[t]}
				</button>
			))}
		</div>
	);
}

/** The coming days, then each of the forecast points. */
function Coming({ detail, forecast, found }: Props) {
	return (
		<>
			{forecast && forecast.slots.length > 0 && (
				<ForecastPanel
					forecast={forecast}
					points={detail.points}
				/>
			)}
			<ul className="grid gap-2 p-4 @xl:grid-cols-3 sm:p-5">
				{detail.points.map((p) => (
					<Point
						key={p.code}
						p={p}
						hit={p.code === found?.code}
					/>
				))}
			</ul>
		</>
	);
}

/** The city's average, then its forecast or its history. */
export default function CityPanel(
	{ detail, forecast, found }: Props,
) {
	const [tab, setTab] = useState<Tab>('forecast');
	const c = detail.city;
	const n = detail.points.length;
	return (
		<>
			<div className="border-b border-slate-100 p-4 sm:p-5">
				<h2 className="text-xl font-bold">{c.name}</h2>
				{found && <FoundNote found={found} />}
				<div className="mt-2 flex flex-wrap items-end gap-x-8
					gap-y-3">
					<div>
						<p className="text-5xl font-bold">
							{c.temp_c?.toFixed(1) ?? '–'}
							<sup className="text-xl font-semibold">
								°C
							</sup>
						</p>
						<p className="text-sm font-medium">
							{c.condition || '–'}
						</p>
						<StrongWind ms={c.wind_ms} />
						<p className="text-xs text-slate-500">
							{n > 0
								? `rata-rata dari ${n} titik; kondisi `
									+ 'diambil yang terburuk'
								: 'belum ada titik prakiraan'}
						</p>
					</div>
					<div className="grid min-w-[240px] max-w-md flex-1
						grid-cols-3 gap-2">
						<Metric label="Kelembapan"
							value={fmt(c.humidity, '%')} />
						<Metric label="Curah hujan"
							value={fmt(c.rain_mm, 'mm')} />
						<Metric label="Angin"
							value={fmt(c.wind_ms, 'm/s')} />
					</div>
				</div>
			</div>
			<TabBar tab={tab} onPick={setTab} />
			{tab === 'forecast' ? (
				<Coming detail={detail} forecast={forecast}
					found={found} />
			) : <HistoryPanel city={c.code} />}
		</>
	);
}
