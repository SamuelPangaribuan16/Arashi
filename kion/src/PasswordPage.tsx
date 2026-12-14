import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { changePassword } from './api';
import type { PasswordChange } from './api';
import { useMe } from './auth';
import { ALERT, CARD, PAGE, SUBMIT, TITLE } from './card';
import { errorText } from './errorText';
import Field from './Field';
import Logo from './Logo';

/** Why the form cannot be sent yet, or an empty string. */
function problem(c: PasswordChange, again: string): string {
	if (!c.old_password || !c.new_password) {
		return 'Isi password lama dan baru.';
	}
	if (c.new_password.length < 8) {
		return 'Password minimal 8 karakter.';
	}
	if (c.new_password !== again) {
		return 'Konfirmasi password tidak sama.';
	}
	return '';
}

function useChange() {
	const navigate = useNavigate();
	const client = useQueryClient();
	return useMutation({
		mutationFn: changePassword,
		onSuccess: (m) => {
			client.setQueryData(['me'], m);
			navigate('/');
		},
	});
}

/** Change your own password; required after an admin reset. */
export default function PasswordPage() {
	const me = useMe();
	const send = useChange();
	const [old, setOld] = useState('');
	const [next, setNext] = useState('');
	const [again, setAgain] = useState('');
	const [local, setLocal] = useState('');
	const forced = me.data?.must_change;

	const submit = (e: FormEvent) => {
		e.preventDefault();
		const c = { old_password: old, new_password: next };
		const msg = problem(c, again);
		setLocal(msg);
		if (!msg) {
			send.mutate(c);
		}
	};
	const error = local || (send.isError ? errorText(send.error) : '');

	return (
		<div className={PAGE}>
			<form onSubmit={submit} className={CARD}>
				<h1 className={TITLE}>
					<Logo />
					Ganti password
				</h1>
				{forced && (
					<p className="mt-2 text-sm text-slate-600">
						Password kamu baru direset admin. Ganti dulu
						untuk melanjutkan.
					</p>
				)}
				<Field
					label={forced ? 'Password sementara'
						: 'Password lama'}
					type="password"
					value={old}
					autoComplete="current-password"
					onChange={setOld}
				/>
				<Field
					label="Password baru"
					type="password"
					value={next}
					autoComplete="new-password"
					onChange={setNext}
				/>
				<Field
					label="Ulangi password baru"
					type="password"
					value={again}
					autoComplete="new-password"
					onChange={setAgain}
				/>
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
					Simpan
				</button>
				{!forced && (
					<p className="mt-5 text-center text-sm">
						<Link to="/" className="text-cyan-700">
							← Kembali ke peta
						</Link>
					</p>
				)}
			</form>
		</div>
	);
}
