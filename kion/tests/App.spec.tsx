import {
	afterEach, beforeEach, describe, expect, it, vi,
} from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import {
	QueryClient,
	QueryClientProvider,
} from '@tanstack/react-query';

import App from './../src/App';

// jsdom has no WebGL, so the map is replaced by an inert fake.
vi.mock('maplibre-gl', () => {
	class FakeMap {
		on(type: string, a: unknown, b?: unknown) {
			const cb = (typeof a === 'function' ? a : b) as () => void;
			if (type === 'load') {
				cb();
			}
		}
		addSource() {}
		addLayer() {}
		getSource() {
			return { setData() {} };
		}
		fitBounds() {}
		setFilter() {}
		getCanvas() {
			return { style: {} };
		}
		remove() {}
	}
	return { Map: FakeMap, setWorkerUrl() {} };
});

const ATTR =
	'Sumber data: BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)';

const base = {
	humidity: 72.7, wind_ms: 1.1, rain_mm: 1.3,
	observed_at: '2026-12-10T07:00:00Z',
};

const PROVINCES = {
	attribution: ATTR,
	data: [
		{ ...base, code: '31', name: 'DKI Jakarta', cities: 3,
			temp_c: 30.3 },
		{ ...base, code: '35', name: 'Jawa Timur', cities: 3,
			temp_c: 28.3 },
	],
};

const CITIES = {
	attribution: ATTR,
	data: [
		{ ...base, code: '31.71', name: 'Jakarta Pusat',
			condition: 'Hujan Ringan', temp_c: 30 },
	],
};

const GEO = { type: 'FeatureCollection', features: [] };

function fakeFetch(url: string) {
	let body: unknown = GEO;
	if (url.endsWith('/api/v1/provinces')) {
		body = PROVINCES;
	} else if (url.includes('/api/v1/provinces/')) {
		body = CITIES;
	}
	return Promise.resolve(new Response(JSON.stringify(body)));
}

function renderAt(path: string) {
	const client = new QueryClient({
		defaultOptions: { queries: { retry: false } },
	});
	return render(
		<QueryClientProvider client={client}>
			<MemoryRouter initialEntries={[path]}>
				<App />
			</MemoryRouter>
		</QueryClientProvider>,
	);
}

describe('App', () => {
	beforeEach(() => {
		vi.stubGlobal('fetch', vi.fn(fakeFetch));
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('lists provinces with temperature and attribution', async () => {
		renderAt('/');
		expect(await screen.findByText('DKI Jakarta'))
			.toBeInTheDocument();
		expect(screen.getByText('Jawa Timur')).toBeInTheDocument();
		expect(screen.getByText('30.3 °C')).toBeInTheDocument();
		expect(screen.getByText(ATTR)).toBeInTheDocument();
	});

	it('opens a province and shows its cities', async () => {
		renderAt('/');
		await userEvent.click(await screen.findByText('DKI Jakarta'));
		expect(await screen.findByText('Jakarta Pusat'))
			.toBeInTheDocument();
		expect(screen.getByText('← Seluruh Indonesia'))
			.toBeInTheDocument();
		expect(screen.getByText(/dari 3 kota\/kabupaten/))
			.toBeInTheDocument();
	});

	it('shows city details when one is picked', async () => {
		renderAt('/provinsi/31');
		await userEvent.click(await screen.findByText('Jakarta Pusat'));
		expect(screen.getByText('Hujan Ringan')).toBeInTheDocument();
		expect(screen.getByText(/Kelembapan 72.7 %/))
			.toBeInTheDocument();
	});

	it('says so when the API is down', async () => {
		const down = vi.fn(() => Promise.reject(new Error('x')));
		vi.stubGlobal('fetch', down);
		renderAt('/');
		expect(await screen.findByText(/Gagal memuat data/))
			.toBeInTheDocument();
		expect(screen.getByText(ATTR)).toBeInTheDocument();
	});
});
