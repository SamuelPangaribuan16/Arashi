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
			condition: 'Hujan Ringan', temp_c: 30,
			village: 'Menteng', district: 'Menteng' },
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

	it('names the village a city forecast is for', async () => {
		renderAt('/provinsi/31');
		expect(await screen.findByText('Menteng, Kec. Menteng'))
			.toBeInTheDocument();
		await userEvent.click(screen.getByText('Jakarta Pusat'));
		expect(screen.getByText(/desa\/kelurahan Menteng/))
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
