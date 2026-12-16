import { useQuery } from '@tanstack/react-query';
import { fetchHistory } from './api';
import type { Month } from './api';
import { byYear, rainClass, rainOf, tempOf } from './cycle';
import type { Year } from './cycle';
import { fmt, monthLabel } from './format';
import HistoryChart from './HistoryChart';

function Legend({ years }: { years: Year[] }) {
	return (
		<ul className="flex gap-3 text-xs">
			{years.map((y) => (
				<li key={y.year} className="flex items-center gap-1">
					<span className="h-2 w-3 rounded-sm"
						style={{ backgroundColor: y.color }} />
					{y.year}
				</li>
			))}
		</ul>
	);
}

/** "158.0 mm · menengah" */
function rainText(mm: number | null): string {
	return mm === null
		? fmt(mm, 'mm')
		: `${fmt(mm, 'mm')} · ${rainClass(mm)}`;
}

function Table({ months }: { months: Month[] }) {
	return (
		<details className="mt-2 text-xs">
			<summary className="cursor-pointer text-cyan-700">
				Lihat angka per bulan
			</summary>
			<table className="mt-2 w-full text-left">
				<thead>
					<tr>
						<th>Bulan</th>
						<th>Suhu rata-rata</th>
						<th>Total hujan</th>
					</tr>
				</thead>
				<tbody>
					{months.map((m) => (
						<tr key={m.month}>
							<td>{monthLabel(m.month)}</td>
							<td>{fmt(m.temp_c, '°C')}</td>
							<td>{rainText(rainOf(m))}</td>
						</tr>
					))}
				</tbody>
			</table>
		</details>
	);
}

const NOTE = 'p-4 text-sm text-slate-600 sm:p-5';

/** The yearly cycle of a city, from NASA POWER. */
export default function HistoryPanel({ city }: { city: string }) {
	const q = useQuery({
		queryKey: ['history', city],
		queryFn: () => fetchHistory(city),
		retry: false,
	});
	if (q.isPending) {
		return <p className={NOTE}>Memuat riwayat…</p>;
	}
	if (q.isError) {
		return <p className={NOTE}>Gagal memuat riwayat.</p>;
	}
	const years = byYear(q.data.data);
	if (years.length === 0) {
		return <p className={NOTE}>Belum ada data riwayat.</p>;
	}
	const shown = q.data.data.filter(
		(m) => years.some((y) => m.month.startsWith(y.year)));
	return (
		<section className="border-b border-slate-100 p-4 sm:p-5">
			<Legend years={years} />
			<h3 className="mt-3 text-sm font-bold">Suhu rata-rata</h3>
			<HistoryChart years={years} unit="°C" pick={tempOf}
				label="Grafik suhu rata-rata per bulan" />
			<h3 className="mt-3 text-sm font-bold">Total hujan</h3>
			<HistoryChart years={years} unit="mm" pick={rainOf} bars
				label="Grafik total hujan per bulan" note={rainClass} />
			<p className="text-xs text-slate-600">
				Kategori per bulan (BMKG): rendah 0–100 mm, menengah
				100–300, tinggi 300–500, sangat tinggi di atas 500.
			</p>
			<p className="text-xs text-slate-500">
				{q.data.attribution}. Perkiraan dari model, bukan alat
				ukur di lokasi.
			</p>
			<Table months={shown} />
		</section>
	);
}
