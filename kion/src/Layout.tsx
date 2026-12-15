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
 * The data and the map share a wide screen half and half; on a
 * phone the map is a strip on top and the data runs below it.
 */
export default function Layout(p: Props) {
	return (
		<div className="flex min-h-screen flex-col bg-slate-100
			text-slate-900 lg:h-screen">
			{p.header}
			<main className="flex flex-1 flex-col lg:min-h-0
				lg:flex-row-reverse">
				<section
					aria-label="Peta"
					className="relative flex shrink-0 flex-col border-b
						border-slate-200 bg-slate-100 p-2 lg:w-1/2
						lg:border-b-0 lg:border-l lg:p-0"
				>
					<div className="relative h-72 overflow-hidden
						rounded-xl sm:h-96 lg:h-auto lg:min-h-0
						lg:flex-1 lg:rounded-none">
						{p.map}
					</div>
					{p.legend && (
						<div className="mt-2 lg:absolute lg:bottom-6
							lg:left-3 lg:z-[1000] lg:mt-0">
							{p.legend}
						</div>
					)}
				</section>
				<section
					aria-label="Data"
					className="min-w-0 bg-white lg:w-1/2 lg:flex-none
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
