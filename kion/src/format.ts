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
