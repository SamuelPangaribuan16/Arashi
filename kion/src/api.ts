import type { FeatureCollection } from './geo';

/** Weather values; null when BMKG sent nothing for the field. */
export interface Weather {
	temp_c: number | null;
	humidity: number | null;
	wind_ms: number | null;
	rain_mm: number | null;
}

export interface ProvinceItem extends Weather {
	code: string;
	name: string;
	cities: number;
	observed_at: string;
}

export interface CityItem extends Weather {
	code: string;
	name: string;
	condition: string;
	observed_at: string;
}

export interface Envelope<T> {
	attribution: string;
	data: T[];
}

/** Required wherever BMKG data is shown. */
export const ATTRIBUTION =
	'Sumber data: BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)';

/** Where the hare API lives; override with VITE_API_URL. */
export const API_URL: string =
	import.meta.env.VITE_API_URL ?? 'http://127.0.0.1:8080';

async function getJSON<T>(url: string): Promise<T> {
	const res = await fetch(url);
	if (!res.ok) {
		throw new Error(`${url}: HTTP ${res.status}`);
	}
	return await res.json() as T;
}

export function fetchProvinces(): Promise<Envelope<ProvinceItem>> {
	return getJSON(`${API_URL}/api/v1/provinces`);
}

export function fetchCities(
	code: string,
): Promise<Envelope<CityItem>> {
	const c = encodeURIComponent(code);
	return getJSON(`${API_URL}/api/v1/provinces/${c}/cities`);
}

/** Boundaries are static files served by this app. */
export function fetchGeo(path: string): Promise<FeatureCollection> {
	return getJSON(`${import.meta.env.BASE_URL}geo/${path}`);
}
