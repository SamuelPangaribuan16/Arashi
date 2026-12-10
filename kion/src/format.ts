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
