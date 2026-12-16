import type { Month } from './api';

/** One colour per year, oldest first. */
export const YEAR_COLORS = ['#2a78d6', '#1baf7a', '#eb6834'];

/** A month's rain total counts only when nearly all days are in. */
const FULL_DAYS = 28;

export const tempOf = (m: Month) => m.temp_c;

export const rainOf = (m: Month) =>
	m.rain_days >= FULL_DAYS ? m.rain_mm : null;

/** BMKG's classes for the rain of a whole month. */
export function rainClass(mm: number): string {
	if (mm <= 100) {
		return 'rendah';
	}
	if (mm <= 300) {
		return 'menengah';
	}
	return mm <= 500 ? 'tinggi' : 'sangat tinggi';
}

/** One year, January to December; null where there is no month. */
export interface Year {
	year: string;
	color: string;
	months: (Month | null)[];
}

/** The last three calendar years of a list of months. */
export function byYear(list: Month[]): Year[] {
	const names = [...new Set(list.map((m) => m.month.slice(0, 4)))]
		.sort().slice(-YEAR_COLORS.length);
	return names.map((year, i) => {
		const months: (Month | null)[] = Array(12).fill(null);
		for (const m of list) {
			if (m.month.startsWith(year)) {
				months[Number(m.month.slice(5)) - 1] = m;
			}
		}
		return { year, color: YEAR_COLORS[i], months };
	});
}
