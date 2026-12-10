import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';
import { ATTRIBUTION } from './api';
import { useMe } from './auth';

/** Shows its children only to logged-in users. */
interface Props {
	children: ReactNode;
}

export default function RequireAuth({ children }: Props) {
	const me = useMe();
	if (me.isPending) {
		return <p className="p-6 text-slate-500">Memuat…</p>;
	}
	if (me.isError) {
		return (
			<div className="p-6 text-sm">
				<p className="text-red-600">
					Gagal memuat data. Pastikan API hare berjalan.
				</p>
				<p className="mt-2 text-xs text-slate-500">
					{ATTRIBUTION}
				</p>
			</div>
		);
	}
	if (me.data === null) {
		return <Navigate to="/masuk" replace />;
	}
	return <>{children}</>;
}
