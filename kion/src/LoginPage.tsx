import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ApiError, sendCredentials } from './api';
import type { Credentials } from './api';
import { useMe } from './auth';
import Logo from './Logo';

type Mode = 'login' | 'register';

const INPUT =
	'mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 '
	+ 'text-sm font-normal text-slate-900 focus:border-cyan-600 '
	+ 'focus:outline-none';
const TAB = 'flex-1 rounded-md px-2 py-1.5 text-sm font-semibold';
const LABEL = 'mt-3 block text-xs font-semibold text-slate-600';
const TABS = 'flex gap-1 rounded-lg bg-slate-100 p-1';
const PAGE =
	'grid min-h-screen place-items-center p-6 '
	+ 'bg-gradient-to-br from-slate-900 to-cyan-900';
const CARD = 'w-full max-w-sm rounded-2xl bg-white p-8 shadow-2xl';
const TITLE = 'flex items-center gap-2 text-2xl font-bold';
const ALERT = 'mt-3 text-sm text-red-600';
const SUBMIT =
	'mt-5 w-full rounded-lg bg-cyan-700 px-4 py-2.5 '
	+ 'font-semibold text-white hover:bg-cyan-800 '
	+ 'disabled:opacity-60';

interface FieldProps {
	label: string;
	type: string;
	value: string;
	autoComplete: string;
	onChange: (_v: string) => void;
}

function Field(p: FieldProps) {
	return (
		<label className={LABEL}>
			{p.label}
			<input
				className={INPUT}
				type={p.type}
				value={p.value}
				autoComplete={p.autoComplete}
				onChange={(e) => p.onChange(e.target.value)}
			/>
		</label>
	);
}

/** Why the form cannot be sent yet, or an empty string. */
function problem(mode: Mode, c: Credentials, again: string): string {
	if (!c.username || !c.password) {
		return 'Isi username dan password.';
	}
	if (mode === 'register' && c.password.length < 8) {
		return 'Password minimal 8 karakter.';
	}
	if (mode === 'register' && c.password !== again) {
		return 'Konfirmasi password tidak sama.';
	}
	return '';
}

function errorText(e: unknown): string {
	return e instanceof ApiError
		? e.message
		: 'Tidak bisa menghubungi server.';
}

function Tabs(p: { mode: Mode; onPick: (_m: Mode) => void }) {
	const pick = (m: Mode) => (
		<button
			type="button"
			role="tab"
			aria-selected={p.mode === m}
			className={TAB + (p.mode === m ? ' bg-white shadow' : '')}
			onClick={() => p.onPick(m)}
		>
			{m === 'login' ? 'Masuk' : 'Daftar'}
		</button>
	);
	return (
		<div role="tablist" className={TABS}>
			{pick('login')}
			{pick('register')}
		</div>
	);
}

/** Login and sign-up in one card. */
export default function LoginPage() {
	const me = useMe();
	const navigate = useNavigate();
	const client = useQueryClient();
	const [mode, setMode] = useState<Mode>('login');
	const [username, setUsername] = useState('');
	const [password, setPassword] = useState('');
	const [again, setAgain] = useState('');
	const [local, setLocal] = useState('');
	const send = useMutation({
		mutationFn: (c: Credentials) => sendCredentials(mode, c),
		onSuccess: (m) => {
			client.setQueryData(['me'], m);
			navigate('/');
		},
	});

	// nobody is logged in here, so drop whatever the last user loaded
	useEffect(() => {
		client.removeQueries({
			predicate: (q) => q.queryKey[0] !== 'me',
		});
	}, [client]);

	if (me.data) {
		return <Navigate to="/" replace />;
	}
	const submit = (e: FormEvent) => {
		e.preventDefault();
		const c = { username, password };
		const msg = problem(mode, c, again);
		setLocal(msg);
		if (!msg) {
			send.mutate(c);
		}
	};
	const switchTo = (m: Mode) => {
		setMode(m);
		setLocal('');
		send.reset();
	};
	const error = local || (send.isError ? errorText(send.error) : '');
	const signup = mode === 'register';
	const cur = 'current-password';

	return (
		<div className={PAGE}>
			<form
				onSubmit={submit}
				className={CARD}
			>
				<h1 className={TITLE}>
					<Logo />
					Arashi
				</h1>
				<p className="mb-5 mt-1 text-sm text-slate-600">
					Dashboard cuaca Indonesia
				</p>
				<Tabs mode={mode} onPick={switchTo} />
				<Field
					label="Username"
					type="text"
					value={username}
					autoComplete="username"
					onChange={setUsername}
				/>
				<Field
					label="Password"
					type="password"
					value={password}
					autoComplete={signup ? 'new-password' : cur}
					onChange={setPassword}
				/>
				{signup && (
					<Field
						label="Ulangi password"
						type="password"
						value={again}
						autoComplete="new-password"
						onChange={setAgain}
					/>
				)}
				{error && (
					<p role="alert" className={ALERT}>
						{error}
					</p>
				)}
				<button
					type="submit"
					disabled={send.isPending}
					className={SUBMIT}
				>
					{signup ? 'Buat akun' : 'Masuk'}
				</button>
			</form>
		</div>
	);
}
