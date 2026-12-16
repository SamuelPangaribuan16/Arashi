/** "30.3 °C"; an en dash when the value is unknown. */
export function fmt(v: number | null, unit: string): string {
	return v === null ? '–' : `${v.toFixed(1)} ${unit}`;
}

/** Timestamp in Jakarta time. */
export function wib(iso: string): string {
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) {
		return '–';
	}
	const s = new Intl.DateTimeFormat('id-ID', {
		dateStyle: 'medium',
		timeStyle: 'short',
		timeZone: 'Asia/Jakarta',
	}).format(d);
	return `${s} WIB`;
}

/** "Sel 16" for a date such as "2026-12-16", in Jakarta time. */
export function dayLabel(date: string): string {
	const d = new Date(`${date}T12:00:00+07:00`);
	if (Number.isNaN(d.getTime())) {
		return date;
	}
	return new Intl.DateTimeFormat('id-ID', {
		weekday: 'short', day: 'numeric', timeZone: 'Asia/Jakarta',
	}).format(d);
}

/** Hour of an instant in Jakarta time, 0 to 23. */
export function wibHour(iso: string): number {
	const d = new Date(iso);
	return (d.getUTCHours() + 7) % 24;
}

/** Data fetched longer ago than this is shown as old. */
export const OLD_AFTER_MS = 12 * 60 * 60 * 1000;

/** True when a crawl ran more than twelve hours before `now`. */
export function isOld(
	iso: string | undefined, now: number = Date.now(),
): boolean {
	const t = iso ? new Date(iso).getTime() : NaN;
	return !Number.isNaN(t) && now - t > OLD_AFTER_MS;
}

/** The earliest of some timestamps; undefined when none is valid. */
export function oldest(
	list: (string | undefined)[],
): string | undefined {
	const ok = list.filter(
		(s): s is string => !!s && !Number.isNaN(Date.parse(s)));
	return ok.sort((a, b) => Date.parse(a) - Date.parse(b))[0];
}

/** How often pages ask the API for newer data. */
export const REFRESH_MS = 60 * 1000;

/** "Jan 2025" for a month such as "2025-01". */
export function monthLabel(month: string): string {
	const d = new Date(`${month}-15T12:00:00Z`);
	if (Number.isNaN(d.getTime())) {
		return month;
	}
	return new Intl.DateTimeFormat('id-ID', {
		month: 'short', year: 'numeric', timeZone: 'UTC',
	}).format(d);
}
