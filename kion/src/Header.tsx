import { Link } from 'react-router-dom';
import type { ProvinceItem } from './api';
import { wib } from './format';
import { useLocate } from './locate';
import Logo from './Logo';
import SearchBox from './SearchBox';

export interface HeaderProps {
	provinces?: ProvinceItem[];
	updated?: string;
	username?: string;
	isAdmin: boolean;
	onPick: (_code: string) => void;
	onLogout: () => void;
}

const NAV = 'text-sm text-cyan-300 hover:underline';

export default function Header(p: HeaderProps) {
	const locate = useLocate();
	return (
		<header className="flex items-center gap-4 bg-slate-900 px-4
			py-2 text-white">
			<h1 className="flex items-center gap-2 text-lg font-bold">
				<Logo />
				Arashi
			</h1>
			<SearchBox
				items={p.provinces ?? []}
				onPick={p.onPick}
				onSpot={locate}
			/>
			<p className="ml-auto text-xs text-slate-300">
				Prakiraan cuaca BMKG
				{p.updated && ` · diperbarui ${wib(p.updated)}`}
			</p>
			{p.isAdmin && (
				<Link to="/admin" className={NAV}>Kelola pengguna</Link>
			)}
			<Link to="/password" className={NAV}>Ganti password</Link>
			<span className="text-sm text-slate-200">{p.username}</span>
			<button
				className="rounded-lg border border-slate-600 px-3 py-1
					text-sm text-slate-200 hover:bg-slate-800"
				onClick={p.onLogout}
			>
				Keluar
			</button>
		</header>
	);
}
