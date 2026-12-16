import { describe, it, expect } from 'vitest';
import { dayRainClass, isStrongWind } from '../src/category';

describe('dayRainClass', () => {
	it('follows the daily bounds of BMKG', () => {
		const mm = [0, 0.5, 20, 21, 50, 51, 100, 101, 150, 151];
		expect(mm.map(dayRainClass)).toEqual(['', 'ringan', 'ringan',
			'sedang', 'sedang', 'lebat', 'lebat', 'sangat lebat',
			'sangat lebat', 'ekstrem']);
		expect(dayRainClass(null)).toBe('');
	});
});

describe('isStrongWind', () => {
	it('starts at 25 knots', () => {
		expect([null, 12.8, 12.9].map(isStrongWind))
			.toEqual([false, false, true]);
	});
});
