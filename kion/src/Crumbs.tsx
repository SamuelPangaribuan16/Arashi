import { Link } from 'react-router-dom';
import type { CityDetail, ProvinceItem } from './api';

export interface Crumb {
	label: string;
	/** Where it leads; the last one, the page itself, has none. */
	to?: string;
}

const LINK = 'inline-flex min-h-11 items-center truncate rounded px-1 '
	+ 'text-cyan-700 hover:underline sm:min-h-9';
const HOME: Crumb = { label: 'Indonesia', to: '/' };

/** The way to a province: the country, then the province. */
export function provinceTrail(code?: string, name?: string): Crumb[] {
	return code ? [HOME, { label: name ?? code }]
		: [{ label: 'Indonesia' }];
}

/** The way to a city: the country, its province, then the city. */
export function cityTrail(
	province: string, city: string,
	list?: ProvinceItem[], detail?: CityDetail,
): Crumb[] {
	const named = list?.find((p) => p.code === province)?.name;
	return [
		HOME,
		{ label: named ?? province, to: `/provinsi/${province}` },
		{ label: detail?.city.name ?? city },
	];
}

const STEP =
	'inline-flex min-h-11 items-center truncate rounded px-1 '
	+ 'sm:min-h-9';

/**
 * Where the visitor is, and a way up to each level above it. It
 * follows the regions, not the history of the browser, so it works
 * the same after a search or from a shared link.
 */
export default function Crumbs({ items }: { items: Crumb[] }) {
	return (
		<nav
			aria-label="Navigasi wilayah"
			className="sticky top-0 z-[1100] border-b border-slate-100
				bg-white/95 px-3 backdrop-blur"
		>
			<ol className="flex items-center gap-1 text-sm">
				{items.map((c, i) => (
					<li
						key={c.label}
						className="flex min-w-0 items-center gap-1"
					>
						{i > 0 && (
							<span
								aria-hidden
								className="text-slate-400"
							>
								›
							</span>
						)}
						{c.to ? (
							<Link
								to={c.to}
								className={LINK}
							>
								{c.label}
							</Link>
						) : (
							<span
								aria-current="page"
								className={STEP + ' font-semibold'}
							>
								{c.label}
							</span>
						)}
					</li>
				))}
			</ol>
		</nav>
	);
}
