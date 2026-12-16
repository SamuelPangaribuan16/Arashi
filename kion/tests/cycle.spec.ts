import { describe, it, expect } from 'vitest';
import { rainClass } from '../src/cycle';

describe('rainClass', () => {
	it('follows the monthly bounds of BMKG', () => {
		expect([0, 100, 101, 300, 301, 500, 501].map(rainClass))
			.toEqual(['rendah', 'rendah', 'menengah', 'menengah',
				'tinggi', 'tinggi', 'sangat tinggi']);
	});
});
