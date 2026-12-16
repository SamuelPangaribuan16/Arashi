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
	const box = { isValid: () => false, extend() {} };
	return {
		map: () => m,
		geoJSON: () => {
			const o = layer();
			o.addTo = () => o;
			o.getBounds = () => box;
			return o;
		},
		layerGroup: layer,
		marker: layer,
		divIcon: () => ({}),
		tileLayer: layer,
		control: { layers: layer },
	};
});

const ATTR =
	'Sumber data: BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)';

const base = {
	humidity: 72.7, wind_ms: 1.1, rain_mm: 1.3,
	observed_at: '2026-12-10T07:00:00Z',
	// one hour ago, so the data does not count as old
	fetched_at: new Date(Date.now() - 3600 * 1000).toISOString(),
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
			condition: 'Hujan Ringan', temp_c: 30, points: 1,
			village: 'Menteng', district: 'Menteng' },
		{ ...base, code: '31.73', name: 'Jakarta Barat',
			condition: 'Berawan', temp_c: 28, points: 3,
			village: '', district: '' },
	],
};

const DETAIL = {
	attribution: ATTR,
	data: {
		city: { ...CITIES.data[1], temp_c: 28.4,
			condition: 'Hujan Lebat' },
		points: [
			{ ...base, code: '31.73.01.1001', village: 'Kebon Jeruk',
				district: 'Kebon Jeruk', lat: -6.19, lon: 106.77,
				condition: 'Berawan', temp_c: 27.1 },
			{ ...base, code: '31.73.02.1001', village: 'Cengkareng',
				district: 'Cengkareng', lat: -6.15, lon: 106.73,
				condition: 'Hujan Lebat', temp_c: 29.7 },
		],
	},
};

const FORECAST = {
	attribution: ATTR,
	data: {
		days: [
			{ date: '2026-12-16', temp_min: 25.2, temp_max: 30.4,
				rain_mm: 4.5, condition: 'Hujan Sedang', slots: 8 },
			{ date: '2026-12-17', temp_min: 26, temp_max: 31,
				rain_mm: 0, condition: 'Cerah Berawan', slots: 8 },
		],
		slots: [
			{ ...base, time: '2026-12-15T17:00:00Z', temp_c: 26,
				condition: 'Berawan', points: [
					{ code: '31.73.01.1001', temp_c: 25,
						rain_mm: 0, condition: 'Berawan' },
				] },
			{ ...base, time: '2026-12-15T20:00:00Z', temp_c: 28,
				condition: 'Hujan Sedang', points: [
					{ code: '31.73.01.1001', temp_c: 27,
						rain_mm: 2, condition: 'Hujan Sedang' },
				] },
		],
	},
};

const NEAREST = {
	data: {
		point: { ...DETAIL.data.points[0] },
		city: { code: '31.73', name: 'Jakarta Barat' },
		province: { code: '31', name: 'DKI Jakarta' },
		distance_km: 3.4,
	},
};

const PLACES = {
	attribution: '© OpenStreetMap contributors',
	data: [
		{ name: 'Kebon Jeruk, Jakarta Barat', lat: -6.19, lon: 106.77,
			kind: 'suburb' },
	],
};

const HISTORY = {
	attribution: 'Data riwayat: NASA POWER',
	data: [
		{ month: '2025-01', days: 31, rain_days: 31, temp_c: 26.1,
			humidity: 80, wind_ms: 2, rain_mm: 310 },
		{ month: '2025-02', days: 28, rain_days: 3, temp_c: 27.2,
			humidity: 78, wind_ms: 2, rain_mm: 12 },
	],
};

const GEO = { type: 'FeatureCollection', features: [] };

// Whether the fake server thinks we have a session.
let loggedIn = true;

function reply(body: unknown, status = 200) {
	return Promise.resolve(
		new Response(JSON.stringify(body), { status }));
}

type Init = Parameters<typeof fetch>[1];

function auth(url: string, init?: Init) {
	if (url.endsWith('/auth/logout')) {
		loggedIn = false;
		return Promise.resolve(new Response(null, { status: 204 }));
	}
	if (url.endsWith('/auth/me')) {
		return loggedIn
			? reply({ username: 'sam' })
			: reply({ error: 'unauthorized' }, 401);
	}
	const c = JSON.parse(String(init?.body ?? '{}'));
	if (url.endsWith('/auth/login') && c.password !== 'rahasia123') {
		return reply({ error: 'username atau password salah' }, 401);
	}
	if (c.username === 'taken') {
		return reply({ error: 'username sudah dipakai' }, 409);
	}
	loggedIn = true;
	return reply({ username: c.username }, 200);
}

function fakeFetch(url: string, init?: Init) {
	if (url.includes('/auth/')) {
		return auth(url, init);
	}
	if (url.endsWith('/api/v1/provinces')) {
		return reply(PROVINCES);
	}
	if (url.includes('/api/v1/search?q=zzzz')) {
		return reply({ attribution: PLACES.attribution, data: [] });
	}
	if (url.includes('/api/v1/search')) {
		return reply(PLACES);
	}
	if (url.includes('/api/v1/nearest?lat=48')) {
		return reply({ error: 'koordinat di luar wilayah Indonesia' }, 400);
	}
	if (url.includes('/api/v1/nearest')) {
		return reply(NEAREST);
	}
	if (url.endsWith('/history')) {
		return reply(HISTORY);
	}
	if (url.includes('/api/v1/cities/31.73/forecast')) {
		return reply(FORECAST);
	}
	if (url.includes('/api/v1/cities/31.99/')) {
		return reply({ error: 'tidak ada data' }, 404);
	}
	if (url.includes('/api/v1/cities/')) {
		return reply(DETAIL);
	}
	if (url.includes('/api/v1/provinces/')) {
		return reply(CITIES);
	}
	return reply(GEO);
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
		loggedIn = true;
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

	it('says nothing about age while the data is fresh', async () => {
		renderAt('/');
		await screen.findByText('DKI Jakarta');
		expect(screen.queryByRole('status')).not.toBeInTheDocument();
	});

	it('marks data from an old crawl, and still shows it', async () => {
		const old = new Date(Date.now() - 30 * 3600 * 1000)
			.toISOString();
		vi.stubGlobal('fetch', vi.fn((url: string, init?: Init) =>
			url.endsWith('/api/v1/provinces')
				? reply({
					attribution: ATTR,
					data: PROVINCES.data.map((p) =>
						({ ...p, fetched_at: old })),
				})
				: fakeFetch(url, init)));
		renderAt('/');
		expect(await screen.findByText('DKI Jakarta'))
			.toBeInTheDocument();
		expect(await screen.findByRole('status'))
			.toHaveTextContent('Data lama');
	});

	it('keeps the data and a small map side by side', async () => {
		renderAt('/provinsi/31');
		const data = await screen.findByRole('region', { name: 'Data' });
		const map = screen.getByRole('region', { name: 'Peta' });
		// the data comes after the map, so a phone shows the map first
		expect(map.compareDocumentPosition(data)
			& Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(await within(data).findByText('Jakarta Pusat'))
			.toBeInTheDocument();
		expect(within(map).getByText('Suhu rata-rata'))
			.toBeInTheDocument();
	});

	it('opens a province and shows its cities', async () => {
		renderAt('/');
		await userEvent.click(await screen.findByText('DKI Jakarta'));
		expect(await screen.findByText('Jakarta Pusat'))
			.toBeInTheDocument();
		const crumbs = screen.getByRole('navigation',
			{ name: 'Navigasi wilayah' });
		expect(within(crumbs).getByRole('link', { name: 'Indonesia' }))
			.toBeInTheDocument();
		expect(crumbs.querySelector('[aria-current="page"]'))
			.toHaveTextContent('DKI Jakarta');
		expect(screen.getByText(/dari 3 kota\/kabupaten/))
			.toBeInTheDocument();
	});

	it('opens the city view when a city is picked', async () => {
		renderAt('/provinsi/31');
		await userEvent.click(await screen.findByText('Jakarta Barat'));
		expect(await screen.findByRole('link', { name: 'DKI Jakarta' }))
			.toBeInTheDocument();
		// each point is a card, and a button for the chart
		expect(screen.getAllByText('Kebon Jeruk')).toHaveLength(2);
		expect(screen.getAllByText('Cengkareng')).toHaveLength(2);
		expect(screen.getAllByText('Hujan Lebat').length)
			.toBeGreaterThan(0);
		expect(screen.getByText(/rata-rata dari 2 titik/))
			.toBeInTheDocument();
		expect(screen.getByText(ATTR)).toBeInTheDocument();
	});

	it('shows the next days and switches to one point', async () => {
		renderAt('/provinsi/31/kabupaten/31.73');
		expect(await screen.findByText('Prakiraan 3 hari'))
			.toBeInTheDocument();
		expect(screen.getByText('25–30°C')).toBeInTheDocument();
		expect(screen.getByText('Hujan Sedang')).toBeInTheDocument();
		expect(screen.getByRole('img', { name: /Grafik/ }))
			.toBeInTheDocument();
		const tabs = screen.getByRole('button', { name: 'Rata-rata' })
			.parentElement as HTMLElement;
		await userEvent.click(
			within(tabs).getByRole('button', { name: 'Kebon Jeruk' }));
		expect(screen.getByRole('img', { name: /Grafik/ }))
			.toBeInTheDocument();
	});

	it('shows the yearly cycle on its own tab', async () => {
		renderAt('/provinsi/31/kabupaten/31.73');
		await userEvent.click(await screen.findByRole('tab', {
			name: 'Riwayat 3 tahun',
		}));
		expect(await screen.findByRole('img', {
			name: 'Grafik total hujan per bulan',
		})).toBeTruthy();
		expect(screen.getByText('310.0 mm · tinggi')).toBeTruthy();
		// a month with only a few days of rain has no total
		expect(screen.queryByText(/12\.0 mm/)).toBeNull();
	});

	it('still shows the city when it has no forecast', async () => {
		renderAt('/provinsi/31/kabupaten/31.99');
		expect(await screen.findByText(/Belum ada data/))
			.toBeInTheDocument();
		expect(screen.queryByText('Prakiraan 3 hari')).toBeNull();
	});

	it('says how many points a city averages', async () => {
		renderAt('/provinsi/31');
		expect(await screen.findByText('rata-rata 3 titik'))
			.toBeInTheDocument();
	});

	it('names the village of a city with a single point', async () => {
		renderAt('/provinsi/31');
		expect(await screen.findByText('Menteng, Kec. Menteng'))
			.toBeInTheDocument();
	});

	it('says so when a city has no data yet', async () => {
		renderAt('/provinsi/31/kabupaten/31.99');
		expect(await screen.findByText(/Belum ada data/))
			.toBeInTheDocument();
	});

	it('goes up from the city view to the province', async () => {
		renderAt('/provinsi/31/kabupaten/31.73');
		await userEvent.click(
			await screen.findByRole('link', { name: 'DKI Jakarta' }));
		expect(await screen.findByText('Jakarta Pusat'))
			.toBeInTheDocument();
		const crumbs = screen.getByRole('navigation',
			{ name: 'Navigasi wilayah' });
		expect(crumbs.querySelector('[aria-current="page"]'))
			.toHaveTextContent('DKI Jakarta');
	});

	it('jumps from the city view to the whole country', async () => {
		renderAt('/provinsi/31/kabupaten/31.73');
		const crumbs = await screen.findByRole('navigation',
			{ name: 'Navigasi wilayah' });
		// the page itself is no link
		expect(crumbs.querySelector('[aria-current="page"]'))
			.not.toBeNull();
		expect(within(crumbs).getAllByRole('link')).toHaveLength(2);
		await userEvent.click(
			within(crumbs).getByRole('link', { name: 'Indonesia' }));
		expect(await screen.findByText('Jawa Timur'))
			.toBeInTheDocument();
	});

	it('finds a province by name and opens it', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi atau tempat'), 'jakar');
		const list = screen.getByRole('listbox');
		await userEvent.click(within(list).getByText('DKI Jakarta'));
		expect(await screen.findByText('Jakarta Pusat'))
			.toBeInTheDocument();
	});

	it('looks up a place and opens the nearest point', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi atau tempat'),
			'kebon jeruk{Enter}');
		await userEvent.click(
			await screen.findByText('Kebon Jeruk, Jakarta Barat'));
		expect(await screen.findByText(/Titik prakiraan terdekat/))
			.toBeInTheDocument();
		expect(screen.getByRole('status'))
			.toHaveTextContent(/Kebon Jeruk.*Kebon Jeruk, \d+\.\d km/);
	});

	it('goes to the nearest point of a pair of coordinates', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi atau tempat'),
			'-6.19, 106.77{Enter}');
		expect(await screen.findByText(/Titik prakiraan terdekat/))
			.toBeInTheDocument();
		expect(fetch).toHaveBeenCalledWith(
			expect.stringContaining('nearest?lat=-6.19&lon=106.77'),
			expect.anything());
	});

	it('explains a spot outside Indonesia', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi atau tempat'),
			'48.8, 2.3{Enter}');
		expect(await screen.findByRole('alert')).toHaveTextContent(
			'koordinat di luar wilayah Indonesia');
	});

	it('says so when no place matches', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi atau tempat'),
			'zzzz{Enter}');
		expect(await screen.findByText('Tempat tidak ditemukan'))
			.toBeInTheDocument();
	});

	it('says so when nothing matches the search', async () => {
		renderAt('/');
		await screen.findByText('Jawa Timur');
		await userEvent.type(
			screen.getByLabelText('Cari provinsi atau tempat'), 'zzz');
		expect(screen.getByText('Tidak ditemukan'))
			.toBeInTheDocument();
	});

	it('shows who is logged in', async () => {
		renderAt('/');
		expect(await screen.findByText('sam')).toBeInTheDocument();
	});

	it('sends visitors with no session to login', async () => {
		loggedIn = false;
		renderAt('/');
		expect(await screen.findByLabelText('Username'))
			.toBeInTheDocument();
		expect(screen.queryByText('DKI Jakarta')).toBeNull();
	});

	it('logs in and shows the map', async () => {
		loggedIn = false;
		renderAt('/masuk');
		await userEvent.type(
			await screen.findByLabelText('Username'), 'sam');
		await userEvent.type(
			screen.getByLabelText('Password'), 'rahasia123');
		await userEvent.click(
			screen.getByRole('button', { name: 'Masuk' }));
		expect(await screen.findByText('DKI Jakarta'))
			.toBeInTheDocument();
	});

	it('shows the server reason for a wrong password', async () => {
		loggedIn = false;
		renderAt('/masuk');
		await userEvent.type(
			await screen.findByLabelText('Username'), 'sam');
		await userEvent.type(
			screen.getByLabelText('Password'), 'salah');
		await userEvent.click(
			screen.getByRole('button', { name: 'Masuk' }));
		expect(await screen.findByRole('alert'))
			.toHaveTextContent('username atau password salah');
	});

	it('checks the sign-up form before sending it', async () => {
		loggedIn = false;
		renderAt('/daftar');
		await userEvent.type(screen.getByLabelText('Username'), 'budi');
		await userEvent.type(
			screen.getByLabelText('Password'), 'rahasia123');
		await userEvent.type(
			screen.getByLabelText('Ulangi password'), 'lain-lagi');
		const make = screen.getByRole('button', { name: 'Buat akun' });
		await userEvent.click(make);
		expect(screen.getByRole('alert'))
			.toHaveTextContent('Konfirmasi password tidak sama.');
		expect(fetch).not.toHaveBeenCalledWith(
			expect.stringContaining('/auth/register'),
			expect.anything());
	});

	it('signs up and lands on the map', async () => {
		loggedIn = false;
		renderAt('/daftar');
		await userEvent.type(screen.getByLabelText('Username'), 'budi');
		await userEvent.type(
			screen.getByLabelText('Password'), 'rahasia123');
		await userEvent.type(
			screen.getByLabelText('Ulangi password'), 'rahasia123');
		await userEvent.click(
			screen.getByRole('button', { name: 'Buat akun' }));
		expect(await screen.findByText('DKI Jakarta'))
			.toBeInTheDocument();
	});

	it('tells a new user that the name is taken', async () => {
		loggedIn = false;
		renderAt('/daftar');
		await userEvent.type(
			screen.getByLabelText('Username'), 'taken');
		await userEvent.type(
			screen.getByLabelText('Password'), 'rahasia123');
		await userEvent.type(
			screen.getByLabelText('Ulangi password'), 'rahasia123');
		await userEvent.click(
			screen.getByRole('button', { name: 'Buat akun' }));
		expect(await screen.findByRole('alert'))
			.toHaveTextContent('username sudah dipakai');
	});

	it('keeps sign-up off the login page', async () => {
		loggedIn = false;
		renderAt('/masuk');
		await screen.findByLabelText('Username');
		expect(screen.queryByLabelText('Ulangi password')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Buat akun' }))
			.toBeNull();
	});

	it('moves between login and sign-up by link', async () => {
		loggedIn = false;
		renderAt('/masuk');
		await userEvent.click(
			await screen.findByRole('link', { name: 'Daftar' }));
		expect(await screen.findByLabelText('Ulangi password'))
			.toBeInTheDocument();
		await userEvent.click(
			screen.getByRole('link', { name: 'Masuk' }));
		await screen.findByRole('button', { name: 'Masuk' });
		expect(screen.queryByLabelText('Ulangi password')).toBeNull();
	});

	it('logs out and goes back to the login page', async () => {
		renderAt('/');
		await userEvent.click(
			await screen.findByRole('button', { name: 'Keluar' }));
		expect(await screen.findByLabelText('Username'))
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
