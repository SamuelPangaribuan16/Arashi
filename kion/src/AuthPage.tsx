import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { Link, Navigate, useNavigate } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { sendCredentials } from './api';
import type { Credentials } from './api';
import { useMe } from './auth';
import { ALERT, CARD, PAGE, SUBMIT, TITLE } from './card';
import { errorText } from './errorText';
import Field from './Field';
import Logo from './Logo';

export type Mode = 'login' | 'register';

const SUBTITLE = 'Dashboard cuaca Indonesia';
const SWITCH = 'mt-5 text-center text-sm text-slate-600';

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

/** Where to go instead: the other form. */
function Switch({ signup }: { signup: boolean }) {
	return (
		<p className={SWITCH}>
			{signup ? 'Sudah punya akun? ' : 'Belum punya akun? '}
			<Link
				to={signup ? '/masuk' : '/daftar'}
				className="font-semibold text-cyan-700"
			>
				{signup ? 'Masuk' : 'Daftar'}
			</Link>
		</p>
	);
}

/**
 * The login form, or the sign-up form when mode is "register". They
 * live on separate pages, so give each route its own key.
 */
export default function AuthPage({ mode }: { mode: Mode }) {
	const me = useMe();
	const navigate = useNavigate();
	const client = useQueryClient();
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
				<p className="mb-2 mt-1 text-sm text-slate-600">
					{signup ? 'Buat akun baru' : SUBTITLE}
				</p>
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
				<Switch signup={signup} />
			</form>
		</div>
	);
}
