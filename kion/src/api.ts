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
	/** When the oldest crawl behind these numbers ran. */
	fetched_at: string;
}

export interface CityItem extends Weather {
	code: string;
	name: string;
	condition: string;
	/** Desa/kelurahan the forecast is for; empty when unknown. */
	village: string;
	district: string;
	/** How many forecast points were averaged. */
	points: number;
	observed_at: string;
	/** When the oldest crawl behind these numbers ran. */
	fetched_at: string;
}

/** One forecast point (a village) of a city. */
export interface PointItem extends Weather {
	code: string;
	village: string;
	district: string;
	lat: number | null;
	lon: number | null;
	condition: string;
	observed_at: string;
}

export interface CityDetail {
	city: CityItem;
	points: PointItem[];
}

/** What one point says about a forecast slot. */
export interface SlotPoint {
	code: string;
	temp_c: number | null;
	rain_mm: number | null;
	condition: string;
}

/** One forecast time of a city: the average, and each point. */
export interface Slot extends Weather {
	time: string;
	condition: string;
	points: SlotPoint[];
}

/** One day (in WIB) of a forecast. */
export interface Day {
	date: string;
	temp_min: number | null;
	temp_max: number | null;
	rain_mm: number | null;
	condition: string;
	slots: number;
}

export interface Forecast {
	slots: Slot[];
	days: Day[];
}

export interface Envelope<T> {
	attribution: string;
	data: T[];
}

/** Required wherever BMKG data is shown. */
export const ATTRIBUTION =
	'Sumber data: BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)';

/**
 * Where the hare API lives; override with VITE_API_URL. It is
 * "localhost", like the page, so the session cookie counts as
 * same-site.
 */
export const API_URL: string =
	import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

/** A failed request; status is the HTTP status. */
export class ApiError extends Error {
	status: number;

	constructor(status: number, message: string) {
		super(message);
		this.status = status;
	}
}

async function reason(res: Response, url: string): Promise<string> {
	try {
		const body = await res.json() as { error?: string };
		if (body.error) {
			return body.error;
		}
	} catch {
		// not JSON; fall through
	}
	return `${url}: HTTP ${res.status}`;
}

async function request<T>(
	url: string, init?: Parameters<typeof fetch>[1],
): Promise<T> {
	const res = await fetch(url, { credentials: 'include', ...init });
	if (!res.ok) {
		throw new ApiError(res.status, await reason(res, url));
	}
	return (res.status === 204 ? undefined : await res.json()) as T;
}

function getJSON<T>(url: string): Promise<T> {
	return request<T>(url);
}

export interface Me {
	username: string;
	role: 'user' | 'admin';
	/** Set after an admin reset: a new password is required. */
	must_change: boolean;
}

export interface Credentials {
	username: string;
	password: string;
}

/** The logged-in user, or null when nobody is. */
export async function fetchMe(): Promise<Me | null> {
	try {
		return await getJSON<Me>(`${API_URL}/api/v1/auth/me`);
	} catch (e) {
		if (e instanceof ApiError && e.status === 401) {
			return null;
		}
		throw e;
	}
}

/** Log in or sign up; both start a session. */
export function sendCredentials(
	kind: 'login' | 'register', c: Credentials,
): Promise<Me> {
	return request<Me>(`${API_URL}/api/v1/auth/${kind}`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(c),
	});
}

export function logout(): Promise<void> {
	return request<void>(`${API_URL}/api/v1/auth/logout`, {
		method: 'POST',
	});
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

export function fetchCityPoints(
	code: string,
): Promise<{ attribution: string; data: CityDetail }> {
	const c = encodeURIComponent(code);
	return getJSON(`${API_URL}/api/v1/cities/${c}/points`);
}

export function fetchForecast(
	code: string,
): Promise<{ attribution: string; data: Forecast }> {
	const c = encodeURIComponent(code);
	return getJSON(`${API_URL}/api/v1/cities/${c}/forecast`);
}

/** A named spot on the map, from the place search. */
export interface Place {
	name: string;
	lat: number;
	lon: number;
	kind: string;
}

/** Required wherever place search results are shown. */
export const SEARCH_ATTRIBUTION = '© OpenStreetMap contributors';

export function searchPlaces(
	q: string,
): Promise<{ attribution: string; data: Place[] }> {
	return getJSON(`${API_URL}/api/v1/search?q=${encodeURIComponent(q)}`);
}

/** The forecast point closest to a spot. */
export interface Nearest {
	point: PointItem;
	city: { code: string; name: string };
	province: { code: string; name: string };
	distance_km: number;
}

export function fetchNearest(
	lat: number, lon: number,
): Promise<{ data: Nearest }> {
	return getJSON(
		`${API_URL}/api/v1/nearest?lat=${lat}&lon=${lon}`);
}

export interface PasswordChange {
	old_password: string;
	new_password: string;
}

const JSON_HEADERS = { 'Content-Type': 'application/json' };

export function changePassword(c: PasswordChange): Promise<Me> {
	return request<Me>(`${API_URL}/api/v1/auth/password`, {
		method: 'POST',
		headers: JSON_HEADERS,
		body: JSON.stringify(c),
	});
}

/** One account, as an admin sees it. */
export interface UserItem {
	id: number;
	username: string;
	role: Me['role'];
	must_change: boolean;
	created_at: string;
}

export function fetchUsers(): Promise<{ data: UserItem[] }> {
	return getJSON(`${API_URL}/api/v1/admin/users`);
}

/** Returns a temporary password, which is shown only once. */
export function resetPassword(
	id: number,
): Promise<{ password: string }> {
	return request(`${API_URL}/api/v1/admin/users/${id}/password`, {
		method: 'POST',
		headers: JSON_HEADERS,
	});
}

export function deleteUser(id: number): Promise<void> {
	return request<void>(`${API_URL}/api/v1/admin/users/${id}`, {
		method: 'DELETE',
	});
}

/** Boundaries are static files served by this app. */
export function fetchGeo(path: string): Promise<FeatureCollection> {
	return getJSON(`${import.meta.env.BASE_URL}geo/${path}`);
}

/** One month of past weather from NASA POWER. */
export interface Month extends Weather {
	month: string;
	days: number;
	/** How many days are behind rain_mm, the month's total. */
	rain_days: number;
}

export function fetchHistory(
	code: string,
): Promise<{ attribution: string; data: Month[] }> {
	const c = encodeURIComponent(code);
	return getJSON(`${API_URL}/api/v1/cities/${c}/history`);
}
