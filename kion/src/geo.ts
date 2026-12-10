import type { Weather } from './api';

export interface Feature {
	type: 'Feature';
	properties: Record<string, unknown>;
	geometry: { type: string; coordinates: unknown };
}

export interface FeatureCollection {
	type: 'FeatureCollection';
	features: Feature[];
}

export const EMPTY: FeatureCollection = {
	type: 'FeatureCollection',
	features: [],
};

/** Temperature scale: degrees Celsius to color. */
export const TEMP_STOPS: Array<[number, string]> = [
	[20, '#3b82f6'],
	[24, '#22d3ee'],
	[27, '#facc15'],
	[30, '#fb923c'],
	[34, '#ef4444'],
];

export const NO_DATA = '#cbd5e1';

type Item = Weather & { code: string };

/** Copy weather values onto the matching features, by region code. */
export function mergeWeather(
	fc: FeatureCollection, items: Item[],
): FeatureCollection {
	const byCode = new Map(items.map((i) => [i.code, i]));
	return {
		...fc,
		features: fc.features.map((f) => {
			const it = byCode.get(String(f.properties.code));
			return {
				...f,
				properties: {
					...f.properties,
					temp_c: it?.temp_c ?? null,
					humidity: it?.humidity ?? null,
					wind_ms: it?.wind_ms ?? null,
					rain_mm: it?.rain_mm ?? null,
				},
			};
		}),
	};
}

export type Bounds = [[number, number], [number, number]];

function collect(c: unknown, acc: number[][]) {
	if (!Array.isArray(c)) {
		return;
	}
	if (typeof c[0] === 'number') {
		acc.push(c as number[]);
		return;
	}
	c.forEach((x) => collect(x, acc));
}

/** Bounding box of all features, or null when there are none. */
export function boundsOf(fc: FeatureCollection): Bounds | null {
	const pts: number[][] = [];
	fc.features.forEach((f) => collect(f.geometry.coordinates, pts));
	if (pts.length === 0) {
		return null;
	}
	const xs = pts.map((p) => p[0]);
	const ys = pts.map((p) => p[1]);
	return [
		[Math.min(...xs), Math.min(...ys)],
		[Math.max(...xs), Math.max(...ys)],
	];
}

function rgb(hex: string): number[] {
	return [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
}

function toHex(v: number): string {
	return Math.round(v).toString(16).padStart(2, '0');
}

/** Color of a temperature, on the same scale the map uses. */
export function tempColor(t: number | null): string {
	if (t === null || Number.isNaN(t)) {
		return NO_DATA;
	}
	const first = TEMP_STOPS[0];
	const last = TEMP_STOPS[TEMP_STOPS.length - 1];
	if (t <= first[0]) {
		return first[1];
	}
	for (let i = 1; i < TEMP_STOPS.length; i++) {
		const [t1, c1] = TEMP_STOPS[i];
		if (t > t1) {
			continue;
		}
		const [t0, c0] = TEMP_STOPS[i - 1];
		const k = (t - t0) / (t1 - t0);
		const a = rgb(c0);
		const b = rgb(c1);
		const mix = a.map((v, j) => toHex(v + (b[j] - v) * k));
		return '#' + mix.join('');
	}
	return last[1];
}

/** Where a region's name goes: center of its biggest part. */
export interface Label {
	code: string;
	name: string;
	lng: number;
	lat: number;
	size: number;
}

function outers(g: Feature['geometry']): number[][][] {
	if (g.type === 'Polygon') {
		return [(g.coordinates as number[][][])[0]];
	}
	return (g.coordinates as number[][][][]).map((p) => p[0]);
}

/** Label spot of a region: middle of its largest outer ring. */
export function labelOf(f: Feature): Label | null {
	let best: Label | null = null;
	for (const ring of outers(f.geometry)) {
		if (ring.length === 0) {
			continue;
		}
		const xs = ring.map((p) => p[0]);
		const ys = ring.map((p) => p[1]);
		const size = (Math.max(...xs) - Math.min(...xs))
			* (Math.max(...ys) - Math.min(...ys));
		if (best === null || size > best.size) {
			best = {
				code: String(f.properties.code),
				name: String(f.properties.name),
				lng: (Math.max(...xs) + Math.min(...xs)) / 2,
				lat: (Math.max(...ys) + Math.min(...ys)) / 2,
				size,
			};
		}
	}
	return best;
}
