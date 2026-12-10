import { useState } from 'react';
import type { ProvinceItem } from './api';

interface Props {
	items: ProvinceItem[];
	onPick: (_code: string) => void;
}

const ROW =
	'flex w-full justify-between gap-2 px-3 py-2 text-left '
	+ 'hover:bg-slate-100';

/** Type a province name, pick it from the dropdown. */
export default function SearchBox({ items, onPick }: Props) {
	const [q, setQ] = useState('');
	const v = q.trim().toLowerCase();
	const hits = v
		? items.filter((p) => p.name.toLowerCase().includes(v))
		: [];
	const pick = (code: string) => {
		setQ('');
		onPick(code);
	};
	return (
		<div className="relative w-full max-w-sm">
			<input
				type="search"
				value={q}
				placeholder="Cari provinsi..."
				aria-label="Cari provinsi"
				autoComplete="off"
				onChange={(e) => setQ(e.target.value)}
				onKeyDown={(e) => e.key === 'Escape' && setQ('')}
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
				</div>
			)}
		</div>
	);
}
