import { useEffect, useState } from 'react';
import { Link, Navigate } from 'react-router-dom';
import {
	useMutation, useQuery, useQueryClient,
} from '@tanstack/react-query';
import {
	ApiError, deleteUser, fetchUsers, resetPassword,
} from './api';
import type { UserItem } from './api';
import { useMe } from './auth';
import { ALERT } from './card';
import { errorText } from './errorText';
import { wib } from './format';

const CELL = 'border-b border-slate-200 px-3 py-2 text-left';
const BUTTON =
	'rounded-lg border px-3 py-1 text-sm disabled:opacity-60 ';
const RESET = BUTTON + 'border-slate-300 hover:bg-slate-100';
const DELETE = BUTTON
	+ 'ml-2 border-red-300 text-red-700 hover:bg-red-50';

interface Temp {
	username: string;
	password: string;
}

/** The accounts, and the two things an admin can do to them. */
function useAccounts() {
	const client = useQueryClient();
	const list = useQuery({
		queryKey: ['users'],
		queryFn: fetchUsers,
		retry: false,
	});
	const [temp, setTemp] = useState<Temp | null>(null);
	const refresh = () =>
		client.invalidateQueries({ queryKey: ['users'] });
	const reset = useMutation({
		mutationFn: (u: UserItem) => resetPassword(u.id),
		onSuccess: (r, u) => {
			setTemp({ username: u.username, password: r.password });
			refresh();
		},
	});
	const remove = useMutation({
		mutationFn: (u: UserItem) => deleteUser(u.id),
		onSuccess: () => {
			setTemp(null);
			refresh();
		},
	});
	const error = list.error ?? reset.error ?? remove.error;

	// a lost session sends the visitor back to the login page
	useEffect(() => {
		if (error instanceof ApiError && error.status === 401) {
			client.invalidateQueries({ queryKey: ['me'] });
		}
	}, [error, client]);

	return {
		users: list.data?.data ?? [],
		temp,
		error,
		busy: reset.isPending || remove.isPending,
		reset: (u: UserItem) => {
			if (window.confirm(`Reset password ${u.username}?`)) {
				reset.mutate(u);
			}
		},
		remove: (u: UserItem) => {
			if (window.confirm(`Hapus akun ${u.username}?`)) {
				remove.mutate(u);
			}
		},
	};
}

interface RowProps {
	user: UserItem;
	own: boolean;
	busy: boolean;
	onReset: (_u: UserItem) => void;
	onRemove: (_u: UserItem) => void;
}

function Row({ user: u, ...p }: RowProps) {
	return (
		<tr>
			<td className={CELL}>{u.username}</td>
			<td className={CELL}>
				{u.role}
				{u.must_change && ' · password sementara'}
			</td>
			<td className={CELL}>{wib(u.created_at)}</td>
			<td className={CELL}>
				{p.own ? (
					<span className="text-sm text-slate-500">
						akunmu
					</span>
				) : (
					<>
						<button
							className={RESET}
							disabled={p.busy}
							onClick={() => p.onReset(u)}
						>
							Reset password
						</button>
						<button
							className={DELETE}
							disabled={p.busy}
							onClick={() => p.onRemove(u)}
						>
							Hapus
						</button>
					</>
				)}
			</td>
		</tr>
	);
}

function TempNotice({ temp }: { temp: Temp }) {
	return (
		<div
			role="status"
			className="mt-4 rounded-lg border border-amber-300
				bg-amber-50 p-3 text-sm"
		>
			Password sementara untuk <b>{temp.username}</b>:{' '}
			<code className="select-all font-bold">
				{temp.password}
			</code>
			<p className="text-xs text-slate-600">
				Hanya tampil sekali. Sampaikan langsung ke orangnya.
			</p>
		</div>
	);
}

function Accounts({ me }: { me: string }) {
	const a = useAccounts();
	return (
		<main className="mx-auto max-w-3xl p-6 text-slate-900">
			<Link to="/" className="text-sm text-cyan-700">
				← Kembali ke peta
			</Link>
			<h1 className="mt-2 text-2xl font-bold">Kelola pengguna</h1>
			{a.error && (
				<p role="alert" className={ALERT}>
					{errorText(a.error)}
				</p>
			)}
			{a.temp && <TempNotice temp={a.temp} />}
			<table className="mt-4 w-full bg-white">
				<thead>
					<tr>
						<th className={CELL}>Username</th>
						<th className={CELL}>Peran</th>
						<th className={CELL}>Dibuat</th>
						<th className={CELL}>Tindakan</th>
					</tr>
				</thead>
				<tbody>
					{a.users.map((u) => (
						<Row
							key={u.id}
							user={u}
							own={u.username === me}
							busy={a.busy}
							onReset={a.reset}
							onRemove={a.remove}
						/>
					))}
				</tbody>
			</table>
		</main>
	);
}

/** Admins only; the server enforces it, this just hides the page. */
export default function AdminPage() {
	const me = useMe();
	if (me.data?.role !== 'admin') {
		return <Navigate to="/" replace />;
	}
	return <Accounts me={me.data.username} />;
}
