/** A spot given as two numbers such as "2.33, 99.1", or null. */
export function parseSpot(text: string): [number, number] | null {
	const t = text.trim();
	const nums = t.match(/-?\d+(?:\.\d+)?/g);
	if (!nums || nums.length !== 2 || !/^[-\d\s.,;]+$/.test(t)) {
		return null;
	}
	return [Number(nums[0]), Number(nums[1])];
}

const EARTH_KM = 6371;

/** Great-circle distance in kilometers. */
export function distanceKM(
	a: [number, number], b: [number, number],
): number {
	const rad = Math.PI / 180;
	const dLat = (b[0] - a[0]) * rad;
	const dLon = (b[1] - a[1]) * rad;
	const h = Math.sin(dLat / 2) ** 2
		+ Math.cos(a[0] * rad) * Math.cos(b[0] * rad)
			* Math.sin(dLon / 2) ** 2;
	return 2 * EARTH_KM * Math.asin(Math.sqrt(h));
}

interface Located {
	code: string;
	lat: number | null;
	lon: number | null;
}

/** The item closest to the spot, with its distance, or null. */
export function nearestOf<T extends Located>(
	items: T[], spot: [number, number],
): { item: T; km: number } | null {
	let best: { item: T; km: number } | null = null;
	for (const item of items) {
		if (item.lat === null || item.lon === null) {
			continue;
		}
		const km = distanceKM(spot, [item.lat, item.lon]);
		if (best === null || km < best.km) {
			best = { item, km };
		}
	}
	return best;
}

/** Farther than this, a point says little about the spot. */
export const FAR_KM = 30;
