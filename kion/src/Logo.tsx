/** Arashi mark: a wave in a circle. */
export default function Logo() {
	return (
		<svg viewBox="0 0 32 32" fill="none" className="h-6 w-6">
			<circle cx="16" cy="16" r="15" fill="#22d3ee" />
			<path
				d="M7 19c2-5 6-8 11-8 3 0 5 1 7 3"
				stroke="#0f172a" strokeWidth="2.2"
				strokeLinecap="round"
			/>
			<path
				d="M9 24c3-3 6-4 10-4 2 0 4 .6 5 1.4"
				stroke="#0f172a" strokeWidth="2.2"
				strokeLinecap="round" opacity=".6"
			/>
		</svg>
	);
}
