import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';
import { ATTRIBUTION } from './api';
import { useMe } from './auth';

interface Props {
	children: ReactNode;
	/** Also show them while the password is temporary. */
	temporary?: boolean;
}

/** Shows its children only to logged-in users. */
export default function RequireAuth({ children, temporary }: Props) {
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
	if (me.data.must_change && !temporary) {
		return <Navigate to="/password" replace />;
	}
	return <>{children}</>;
}
