import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import { SEARCH_ATTRIBUTION, searchPlaces } from './api';
import type { Place, ProvinceItem } from './api';
import { errorText } from './errorText';
import { parseSpot } from './place';

/** Go to the forecast point nearest to a spot. */
type SpotFn = (_lat: number, _lon: number, _name: string) =>
	Promise<void>;

interface Props {
	items: ProvinceItem[];
	onPick: (_code: string) => void;
	onSpot: SpotFn;
}

const ROW =
	'flex w-full justify-between gap-2 px-3 py-2 text-left '
	+ 'hover:bg-slate-100';

/** What the box is showing besides the province matches. */
interface Lookup {
	places: Place[] | null;
	busy: boolean;
	error: string;
}

const IDLE: Lookup = { places: null, busy: false, error: '' };

function useLookup(onSpot: Props['onSpot']) {
	const [look, setLook] = useState<Lookup>(IDLE);
	const go = (lat: number, lon: number, name: string) => {
		setLook({ ...IDLE, busy: true });
		onSpot(lat, lon, name).then(
			() => setLook(IDLE),
			(e) => setLook({ ...IDLE, error: errorText(e) }),
		);
	};
	const search = (q: string) => {
		const spot = parseSpot(q);
		if (spot) {
			go(spot[0], spot[1], `${spot[0]}, ${spot[1]}`);
			return;
		}
		setLook({ ...IDLE, busy: true });
		searchPlaces(q).then(
			(r) => setLook({ ...IDLE, places: r.data }),
			(e) => setLook({ ...IDLE, error: errorText(e) }),
		);
	};
	return { look, go, search, reset: () => setLook(IDLE) };
}

/** "Laguboti, Toba, Sumut" is called Laguboti. */
function shortName(p: Place): string {
	return p.name.split(',')[0];
}

function Places({ look, go }: {
	look: Lookup;
	go: (_lat: number, _lon: number, _name: string) => void;
}) {
	if (look.busy) {
		return <p className="px-3 py-2 text-slate-500">Mencari…</p>;
	}
	if (look.error) {
		return <p role="alert" className="px-3 py-2 text-red-600">
			{look.error}
		</p>;
	}
	if (look.places === null) {
		return null;
	}
	if (look.places.length === 0) {
		return <p className="px-3 py-2 text-slate-500">
			Tempat tidak ditemukan
		</p>;
	}
	return (
		<>
			{look.places.map((p) => (
				<button
					key={`${p.lat},${p.lon},${p.name}`}
					className={ROW}
					onClick={() => go(p.lat, p.lon, shortName(p))}
				>
					{p.name}
				</button>
			))}
			<p className="px-3 py-1 text-[11px] text-slate-400">
				{SEARCH_ATTRIBUTION}
			</p>
		</>
	);
}

/**
 * Type a province name for an instant match, or press Enter to look
 * up any place, or a spot such as "2.33, 99.1".
 */
export default function SearchBox({ items, onPick, onSpot }: Props) {
	const [q, setQ] = useState('');
	const { look, go, search, reset } = useLookup(onSpot);
	const v = q.trim().toLowerCase();
	const hits = v
		? items.filter((p) => p.name.toLowerCase().includes(v))
		: [];
	const pick = (code: string) => {
		setQ('');
		reset();
		onPick(code);
	};
	const key = (e: KeyboardEvent) => {
		if (e.key === 'Escape') {
			setQ('');
			reset();
		} else if (e.key === 'Enter' && v.length >= 2) {
			search(q.trim());
		}
	};
	return (
		<div className="relative w-full max-w-sm">
			<input
				type="search"
				value={q}
				placeholder="Cari provinsi, tempat, atau koordinat…"
				aria-label="Cari provinsi atau tempat"
				autoComplete="off"
				onChange={(e) => {
					setQ(e.target.value);
					reset();
				}}
				onKeyDown={key}
				className="w-full rounded-lg border border-slate-700
					bg-slate-800 px-3 py-2 text-sm text-white
					placeholder:text-slate-400"
			/>
			{v && (
				<div
					role="listbox"
					className="absolute left-0 right-0 top-full z-[2000]
						mt-1 max-h-80 overflow-auto rounded-lg bg-white
						text-sm text-slate-900 shadow-xl"
				>
					{hits.slice(0, 8).map((p) => (
						<button
							key={p.code}
							className={ROW}
							onClick={() => pick(p.code)}
						>
							{p.name}
							<small className="text-slate-400">
								{p.code}
							</small>
						</button>
					))}
					{hits.length === 0 && (
						<p className="px-3 py-2 text-slate-500">
							Tidak ditemukan
						</p>
					)}
					<p className="border-t border-slate-100 px-3 py-1
						text-[11px] text-slate-500">
						Tekan Enter untuk mencari tempat atau koordinat
					</p>
					<Places look={look} go={go} />
				</div>
			)}
		</div>
	);
}
