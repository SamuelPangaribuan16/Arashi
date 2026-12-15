import type { ReactNode } from 'react';

interface Props {
	header: ReactNode;
	/** Stays on top of the data while it scrolls. */
	crumbs?: ReactNode;
	/** The map; it fills the box it is given. */
	map: ReactNode;
	legend?: ReactNode;
	footer: string;
	/** The data: the most important part of the page. */
	children: ReactNode;
}

/**
 * The data and the map are two cards side by side (the map a bit
 * wider, so the page does not look cut in half); on a phone the
 * map is a strip on top, the data below.
 */
export default function Layout(p: Props) {
	return (
		<div className="flex min-h-screen flex-col bg-slate-100
			text-slate-900 lg:h-screen">
			{p.header}
			<main className="flex flex-1 flex-col gap-3 p-2
				lg:min-h-0 lg:flex-row-reverse lg:p-3">
				<section
					aria-label="Peta"
					className="relative flex shrink-0 flex-col
						lg:w-[57%]"
				>
					<div className="relative h-72 overflow-hidden
						rounded-2xl shadow-sm ring-1 ring-slate-200
						sm:h-96 lg:h-auto lg:min-h-0 lg:flex-1">
						{p.map}
					</div>
					{p.legend && (
						<div className="mt-2 lg:absolute lg:bottom-5
							lg:left-3 lg:z-[1000] lg:mt-0">
							{p.legend}
						</div>
					)}
				</section>
				<section
					aria-label="Data"
					className="@container min-w-0 overflow-clip
						rounded-2xl bg-white shadow-sm ring-1
						ring-slate-200 lg:min-h-0 lg:flex-1
						lg:overflow-y-auto"
				>
					{p.crumbs}
					{p.children}
				</section>
			</main>
			<footer className="border-t border-slate-200 bg-white px-4
				py-1 text-xs text-slate-500">
				{p.footer}
			</footer>
		</div>
	);
}
