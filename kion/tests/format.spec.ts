import { describe, it, expect } from 'vitest';
import {
	dayLabel, fmt, isOld, oldest, wib, wibHour, monthLabel,
} from '../src/format';

describe('fmt', () => {
	it('shows one decimal and the unit', () => {
		expect(fmt(30.333, '°C')).toBe('30.3 °C');
		expect(fmt(0, 'mm')).toBe('0.0 mm');
	});

	it('shows a dash when unknown', () => {
		expect(fmt(null, '°C')).toBe('–');
	});
});

describe('wib', () => {
	it('labels Jakarta time', () => {
		const s = wib('2026-12-10T07:00:00Z');
		expect(s).toContain('WIB');
		expect(s).toContain('2026');
	});

	it('survives garbage', () => {
		expect(wib('nope')).toBe('–');
	});
});

describe('dayLabel', () => {
	it('names the weekday and date in Jakarta time', () => {
		expect(dayLabel('2026-12-16')).toMatch(/Rab.*16/);
	});

	it('hands back what it cannot read', () => {
		expect(dayLabel('besok')).toBe('besok');
	});
});

describe('wibHour', () => {
	it('counts hours in Jakarta time', () => {
		expect(wibHour('2026-12-15T17:00:00Z')).toBe(0);
		expect(wibHour('2026-12-15T09:00:00Z')).toBe(16);
	});
});

describe('isOld', () => {
	const now = Date.parse('2026-12-16T12:00:00Z');

	it('is old after twelve hours', () => {
		expect(isOld('2026-12-15T23:00:00Z', now)).toBe(true);
		expect(isOld('2026-12-16T03:00:00Z', now)).toBe(false);
	});

	it('is not old when the time is unknown', () => {
		expect(isOld(undefined, now)).toBe(false);
		expect(isOld('nope', now)).toBe(false);
	});
});

describe('oldest', () => {
	it('picks the earliest valid time', () => {
		expect(oldest([
			'2026-12-16T03:00:00Z', undefined,
			'2026-12-14T03:00:00Z', 'nope',
		])).toBe('2026-12-14T03:00:00Z');
	});

	it('is undefined without any', () => {
		expect(oldest([])).toBeUndefined();
	});
});

describe('monthLabel', () => {
	it('names the month, or returns what it cannot read', () => {
		expect(monthLabel('2025-01')).toMatch(/Jan.*2025/);
		expect(monthLabel('lama')).toBe('lama');
	});
});
