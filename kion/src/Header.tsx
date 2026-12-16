import { Link } from 'react-router-dom';
import type { ProvinceItem } from './api';
import { isOld, wib } from './format';
import { useLocate } from './locate';
import Logo from './Logo';
import SearchBox from './SearchBox';

export interface HeaderProps {
	provinces?: ProvinceItem[];
	/** When the data was fetched; the oldest crawl behind it. */
	fetched?: string;
	username?: string;
	isAdmin: boolean;
	onPick: (_code: string) => void;
	onLogout: () => void;
}

const NAV = 'text-sm text-cyan-300 hover:underline';

export default function Header(p: HeaderProps) {
	const locate = useLocate();
	return (
		<header className="flex flex-wrap items-center gap-x-4 gap-y-2
			bg-slate-900 px-3 py-2 text-white sm:px-4">
			<h1 className="flex items-center gap-2 text-lg font-bold">
				<Logo />
				Arashi
			</h1>
			<div className="order-last w-full sm:order-none sm:w-auto
				sm:flex-1">
				<SearchBox
					items={p.provinces ?? []}
					onPick={p.onPick}
					onSpot={locate}
				/>
			</div>
			<p className="hidden text-xs text-slate-300 xl:block">
				Prakiraan cuaca BMKG
				{p.fetched && ` · diambil ${wib(p.fetched)}`}
			</p>
			{isOld(p.fetched) && p.fetched && (
				<p
					role="status"
					className="rounded-full bg-amber-300 px-3 py-0.5
						text-xs font-semibold text-slate-900"
				>
					Data lama, diambil {wib(p.fetched)}. Menunggu
					pembaruan.
				</p>
			)}
			<nav className="ml-auto flex flex-wrap items-center
				justify-end gap-x-3 gap-y-1">
				{p.isAdmin && (
					<Link to="/admin" className={NAV}>
						Kelola pengguna
					</Link>
				)}
				<Link to="/password" className={NAV}>
					Ganti password
				</Link>
				<span className="text-sm text-slate-200">
					{p.username}
				</span>
				<button
					className="rounded-lg border border-slate-600 px-3
						py-1 text-sm text-slate-200 hover:bg-slate-800"
					onClick={p.onLogout}
				>
					Keluar
				</button>
			</nav>
		</header>
	);
}
