import { NO_DATA, TEMP_STOPS } from './geo';

const last = TEMP_STOPS.length - 1;

/** Color scale of the map. */
export default function Legend() {
	const pct = (i: number) => (i / last) * 100;
	const stops = TEMP_STOPS.map(([, c], i) => `${c} ${pct(i)}%`);
	const style = {
		background: `linear-gradient(to right, ${stops.join(', ')})`,
	};
	return (
		<div className="rounded-xl bg-white/95 px-3 py-2 text-xs
			text-slate-600 shadow-md">
			<h4 className="mb-1.5 text-[11px] font-semibold uppercase
				tracking-wide text-slate-500">
				Suhu rata-rata
			</h4>
			<div className="h-2.5 w-44 rounded" style={style} />
			<div className="mt-1 flex justify-between">
				<span>≤ {TEMP_STOPS[0][0]} °C</span>
				<span>≥ {TEMP_STOPS[last][0]} °C</span>
			</div>
			<div className="mt-1.5 flex items-center gap-1.5">
				<span
					className="h-3 w-3 rounded border border-slate-300"
					style={{ background: NO_DATA }}
				/>
				tidak ada data
			</div>
		</div>
	);
}
