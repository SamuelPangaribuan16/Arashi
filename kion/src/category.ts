/** BMKG's classes for the rain of one day; empty when it is dry. */
export function dayRainClass(mm: number | null): string {
	if (mm === null || mm < 0.5) {
		return '';
	}
	if (mm <= 20) {
		return 'ringan';
	}
	if (mm <= 50) {
		return 'sedang';
	}
	if (mm <= 100) {
		return 'lebat';
	}
	return mm <= 150 ? 'sangat lebat' : 'ekstrem';
}

/** 25 knots, from which BMKG counts wind as extreme weather. */
const STRONG_WIND_MS = 12.9;

export function isStrongWind(ms: number | null): boolean {
	return ms !== null && ms >= STRONG_WIND_MS;
}
