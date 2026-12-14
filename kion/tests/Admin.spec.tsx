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

// The map is not under test here.
vi.mock('./../src/MapPage', () => ({
	default: () => <p>peta</p>,
}));

const created_at = '2026-12-14T05:00:00Z';
const USERS = [
	{ id: 1, username: 'bos', role: 'admin', must_change: false,
		created_at },
	{ id: 2, username: 'budi', role: 'user', must_change: false,
		created_at },
];

let me = { username: 'bos', role: 'admin', must_change: false };
let users = USERS;

function reply(body: unknown, status = 200) {
	return Promise.resolve(
		new Response(JSON.stringify(body), { status }));
}

type Init = Parameters<typeof fetch>[1];

function fakeFetch(url: string, init?: Init) {
	if (url.endsWith('/auth/me')) {
		return reply(me);
	}
	if (url.endsWith('/auth/password')) {
		const c = JSON.parse(String(init?.body));
		if (c.old_password !== 'sementara1') {
			return reply({ error: 'password lama salah' }, 403);
		}
		me = { ...me, must_change: false };
		return reply(me);
	}
	if (url.endsWith('/admin/users/2/password')) {
		return reply({ password: 'Abc123xyz' });
	}
	if (init?.method === 'DELETE') {
		users = USERS.slice(0, 1);
		return Promise.resolve(new Response(null, { status: 204 }));
	}
	return reply({ data: users });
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

async function fill(old: string, next: string, again: string) {
	const type = async(label: RegExp, v: string) =>
		userEvent.type(screen.getByLabelText(label), v);
	await type(/^Password (sementara|lama)$/, old);
	await type(/^Password baru$/, next);
	await type(/^Ulangi password baru$/, again);
	await userEvent.click(
		screen.getByRole('button', { name: 'Simpan' }));
}

describe('accounts', () => {
	beforeEach(() => {
		me = { username: 'bos', role: 'admin', must_change: false };
		users = USERS;
		vi.stubGlobal('fetch', vi.fn(fakeFetch));
		vi.stubGlobal('confirm', vi.fn(() => true));
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('lists users, without actions on yourself', async() => {
		renderAt('/admin');
		expect(await screen.findByText('budi')).toBeInTheDocument();
		expect(screen.getByText('akunmu')).toBeInTheDocument();
		expect(screen.getAllByRole('button', { name: 'Hapus' }))
			.toHaveLength(1);
	});

	it('shows the temporary password after a reset', async() => {
		renderAt('/admin');
		await userEvent.click(await screen.findByRole(
			'button', { name: 'Reset password' }));
		expect(await screen.findByRole('status'))
			.toHaveTextContent('Abc123xyz');
	});

	it('deletes only after confirmation', async() => {
		vi.stubGlobal('confirm', vi.fn(() => false));
		renderAt('/admin');
		const del = await screen.findByRole(
			'button', { name: 'Hapus' });
		await userEvent.click(del);
		expect(screen.getByText('budi')).toBeInTheDocument();

		vi.stubGlobal('confirm', vi.fn(() => true));
		await userEvent.click(del);
		await vi.waitFor(() =>
			expect(screen.queryByText('budi')).toBeNull());
	});

	it('keeps other users out of the admin page', async() => {
		me = { username: 'budi', role: 'user', must_change: false };
		renderAt('/admin');
		expect(await screen.findByText('peta')).toBeInTheDocument();
	});

	it('forces a new password after a reset', async() => {
		me = { username: 'budi', role: 'user', must_change: true };
		renderAt('/');
		expect(await screen.findByText(/direset admin/))
			.toBeInTheDocument();
		expect(screen.queryByText('peta')).toBeNull();

		await fill('sementara1', 'rahasia-baru', 'rahasia-baru');
		expect(await screen.findByText('peta')).toBeInTheDocument();
	});

	it('explains a rejected password change', async() => {
		renderAt('/password');
		await screen.findByRole('button', { name: 'Simpan' });
		await fill('salah-sekali', 'rahasia-baru', 'beda-lagi-ya');
		expect(screen.getByRole('alert'))
			.toHaveTextContent('Konfirmasi password tidak sama.');
		await userEvent.clear(
			screen.getByLabelText('Ulangi password baru'));
		await userEvent.type(
			screen.getByLabelText('Ulangi password baru'),
			'rahasia-baru');
		await userEvent.click(
			screen.getByRole('button', { name: 'Simpan' }));
		expect(await screen.findByText('password lama salah'))
			.toBeInTheDocument();
	});
});
