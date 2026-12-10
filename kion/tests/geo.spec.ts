import { describe, it, expect } from 'vitest';
import {
	boundsOf, labelOf, mergeWeather, NO_DATA, tempColor,
} from '../src/geo';
import type { Feature, FeatureCollection } from '../src/geo';

const fc: FeatureCollection = {
	type: 'FeatureCollection',
	features: [
		{
			type: 'Feature',
			properties: { code: '31', name: 'DKI Jakarta' },
			geometry: {
				type: 'Polygon',
				coordinates: [
					[[106, -6], [107, -6], [107, -7], [106, -6]],
				],
			},
		},
		{
			type: 'Feature',
			properties: { code: '32', name: 'Jawa Barat' },
			geometry: {
				type: 'MultiPolygon',
				coordinates: [[
					[[108, -7], [109, -7], [109, -8], [108, -7]],
				]],
			},
		},
	],
};

describe('mergeWeather', () => {
	it('copies values by code and nulls the rest', () => {
		const out = mergeWeather(fc, [{
			code: '31', temp_c: 30.3, humidity: 70, wind_ms: null,
			rain_mm: 1,
		}]);
		expect(out.features[0].properties.temp_c).toBe(30.3);
		expect(out.features[0].properties.wind_ms).toBeNull();
		expect(out.features[1].properties.temp_c).toBeNull();
		expect(out.features[1].properties.name).toBe('Jawa Barat');
		// input is not mutated
		expect(fc.features[0].properties.temp_c).toBeUndefined();
	});
});

describe('boundsOf', () => {
	it('spans Polygon and MultiPolygon features', () => {
		expect(boundsOf(fc)).toEqual([[106, -8], [109, -6]]);
	});

	it('is null without features', () => {
		expect(boundsOf({ type: 'FeatureCollection', features: [] }))
			.toBeNull();
	});
});

describe('tempColor', () => {
	it('is grey when unknown', () => {
		expect(tempColor(null)).toBe(NO_DATA);
		expect(tempColor(NaN)).toBe(NO_DATA);
	});

	it('clamps and interpolates', () => {
		expect(tempColor(0)).toBe('#3b82f6');
		expect(tempColor(50)).toBe('#ef4444');
		expect(tempColor(27)).toBe('#facc15');
		expect(tempColor(25.5)).toMatch(/^#[0-9a-f]{6}$/);
		expect(tempColor(25.5)).not.toBe(tempColor(24));
	});
});

describe('labelOf', () => {
	it('centers on the biggest part of a multi-part region', () => {
		const f: Feature = {
			type: 'Feature',
			properties: { code: '51', name: 'Bali' },
			geometry: {
				type: 'MultiPolygon',
				coordinates: [
					[[[0, 0], [1, 0], [1, 1], [0, 0]]],
					[[[10, 10], [14, 10], [14, 16], [10, 10]]],
				],
			},
		};
		const l = labelOf(f);
		expect(l?.name).toBe('Bali');
		expect(l?.lng).toBe(12);
		expect(l?.lat).toBe(13);
	});

	it('is null when there is nothing to draw', () => {
		const f: Feature = {
			type: 'Feature',
			properties: { code: 'x', name: 'x' },
			geometry: { type: 'Polygon', coordinates: [[]] },
		};
		expect(labelOf(f)).toBeNull();
	});
});
