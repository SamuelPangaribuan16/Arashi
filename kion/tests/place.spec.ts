import { describe, expect, it } from 'vitest';
import { distanceKM, nearestOf, parseSpot } from '../src/place';

describe('parseSpot', () => {
	it('reads two numbers with common separators', () => {
		expect(parseSpot('2.33, 99.1')).toEqual([2.33, 99.1]);
		expect(parseSpot('-6.2 106.8')).toEqual([-6.2, 106.8]);
		expect(parseSpot(' -6.2;106.8 ')).toEqual([-6.2, 106.8]);
	});

	it('leaves names and odd text alone', () => {
		expect(parseSpot('laguboti')).toBeNull();
		expect(parseSpot('2.33')).toBeNull();
		expect(parseSpot('1, 2, 3')).toBeNull();
		expect(parseSpot('jalan 12 no 3')).toBeNull();
	});
});

describe('distanceKM', () => {
	it('is about 111 km per degree of latitude', () => {
		expect(distanceKM([0, 100], [1, 100])).toBeCloseTo(111.2, 0);
		expect(distanceKM([2, 99], [2, 99])).toBe(0);
	});
});

describe('nearestOf', () => {
	const items = [
		{ code: 'a', lat: 2.33, lon: 99.1 },
		{ code: 'b', lat: 2.6, lon: 99.4 },
		{ code: 'c', lat: null, lon: null },
	];

	it('picks the closest with a position', () => {
		const got = nearestOf(items, [2.58, 99.38]);
		expect(got?.item.code).toBe('b');
		expect(got?.km).toBeLessThan(5);
	});

	it('gives null when none has a position', () => {
		expect(nearestOf([items[2]], [0, 100])).toBeNull();
		expect(nearestOf([], [0, 100])).toBeNull();
	});
});
