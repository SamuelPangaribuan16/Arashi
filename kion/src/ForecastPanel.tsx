import { useState } from 'react';
import { dayRainClass } from './category';
import type { Day, Forecast, PointItem } from './api';
import ForecastChart from './ForecastChart';
import { dayLabel, fmt } from './format';

function DayCard({ day }: { day: Day }) {
	const range = day.temp_min === null || day.temp_max === null
		? '–'
		: `${Math.round(day.temp_min)}–${Math.round(day.temp_max)}°C`;
	const rain = dayRainClass(day.rain_mm);
	return (
		<li className="flex-1 rounded-xl bg-slate-50 p-2.5 text-center
			text-xs">
			<b className="block text-sm">{dayLabel(day.date)}</b>
			<span className="block font-semibold">{range}</span>
			<span className="block text-slate-600">
				{day.condition || '–'}
			</span>
			<span className="block text-slate-500">
				hujan {fmt(day.rain_mm, 'mm')}
				{rain && ` · ${rain}`}
			</span>
		</li>
	);
}

interface Props {
	forecast: Forecast;
	points: PointItem[];
}

const TAB = 'rounded-full border px-2 py-0.5 text-xs ';
const ON = TAB + 'border-cyan-700 bg-cyan-700 text-white';
const OFF = TAB + 'border-slate-300 text-slate-700';

/** Days and a chart; average of the points, or one point. */
export default function ForecastPanel({ forecast, points }: Props) {
	const [show, setShow] = useState('avg');
	return (
		<section className="border-b border-slate-100 p-4 sm:p-5">
			<h3 className="text-sm font-bold">Prakiraan 3 hari</h3>
			<div className="mt-3 grid gap-4 @xl:grid-cols-[170px_1fr]">
				<ul className="flex gap-2 @xl:flex-col">
					{forecast.days.map((d) => (
						<DayCard key={d.date} day={d} />
					))}
				</ul>
				<div className="min-w-0">
					<div className="flex flex-wrap gap-1">
						<button
							className={show === 'avg' ? ON : OFF}
							onClick={() => setShow('avg')}
						>
							Rata-rata
						</button>
						{points.map((p) => (
							<button
								key={p.code}
								className={show === p.code ? ON : OFF}
								onClick={() => setShow(p.code)}
							>
								{p.village || p.code}
							</button>
						))}
					</div>
					<ForecastChart slots={forecast.slots} show={show} />
					<p className="text-xs text-slate-500">
						Per 3 jam, waktu WIB. Garis suhu, batang hujan.
					</p>
				</div>
			</div>
		</section>
	);
}
