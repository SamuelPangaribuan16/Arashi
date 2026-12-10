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
		<div className="rounded bg-white/90 p-2 text-xs text-slate-600">
			<div className="h-2 w-40 rounded" style={style} />
			<div className="mt-1 flex justify-between">
				<span>≤ {TEMP_STOPS[0][0]} °C</span>
				<span>≥ {TEMP_STOPS[last][0]} °C</span>
			</div>
			<div className="mt-1 flex items-center gap-1">
				<span
					className="h-2 w-2 rounded-full"
					style={{ background: NO_DATA }}
				/>
				tidak ada data
			</div>
		</div>
	);
}
