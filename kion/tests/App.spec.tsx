import {
	afterEach, beforeEach, describe, expect, it, vi,
} from 'vitest';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import {
	QueryClient,
	QueryClientProvider,
} from '@tanstack/react-query';

import App from './../src/App';

// jsdom cannot lay out a map, so leaflet is replaced by an inert fake.
vi.mock('leaflet', () => {
	const layer = (): Record<string, unknown> => {
		const o: Record<string, unknown> = {
			addTo: () => o,
			remove() {},
			addLayer() {},
			eachLayer() {},
			on: () => o,
			getElement: () => undefined,
		};
		return o;
	};
	const m: Record<string, unknown> = {
		setView: () => m,
		fitBounds() {},
		on: () => m,
		remove() {},
		getSize: () => ({ x: 100, y: 100 }),
		latLngToContainerPoint: () => ({ x: 0, y: 0 }),
		attributionControl: { addAttribution() {} },
	};
	return {
		map: () => m,
		geoJSON: layer,
		layerGroup: layer,
		marker: layer,
		divIcon: () => ({}),
	};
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

	it('finds a province by name and opens it', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi'), 'jakar');
		const list = screen.getByRole('listbox');
		await userEvent.click(within(list).getByText('DKI Jakarta'));
		expect(await screen.findByText('Jakarta Pusat'))
			.toBeInTheDocument();
	});

	it('says so when nothing matches the search', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi'), 'zzz');
		expect(screen.getByText('Tidak ditemukan'))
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
