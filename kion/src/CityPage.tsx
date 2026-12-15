import { useMemo } from 'react';
import {
	useNavigate, useParams, useSearchParams,
} from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
	ApiError, ATTRIBUTION, fetchCityPoints, fetchForecast, fetchGeo,
	fetchProvinces,
} from './api';
import { useSession } from './auth';
import CityPanel from './CityPanel';
import type { Found } from './CityPanel';
import { EMPTY } from './geo';
import Header from './Header';
import { nearestOf } from './place';
import PointMap from './PointMap';
import type { Spot } from './PointMap';

const REFRESH = 10 * 60 * 1000;

/** Server data for one city: its points and its outline. */
function useCityData(province: string, city: string) {
	const detail = useQuery({
		queryKey: ['points', city],
		queryFn: () => fetchCityPoints(city),
		refetchInterval: REFRESH,
		retry: false,
	});
	const forecast = useQuery({
		queryKey: ['forecast', city],
		queryFn: () => fetchForecast(city),
		refetchInterval: REFRESH,
		retry: false,
	});
	const provinces = useQuery({
		queryKey: ['provinces'],
		queryFn: fetchProvinces,
		refetchInterval: REFRESH,
	});
	const geo = useQuery({
		queryKey: ['geo', province],
		queryFn: () => fetchGeo(`cities/${province}.geojson`),
		staleTime: Infinity,
	});
	const boundary = useMemo(() => ({
		...EMPTY,
		features: (geo.data ?? EMPTY).features.filter(
			(f) => String(f.properties.code) === city),
	}), [geo.data, city]);
	const err = detail.error;
	return {
		detail: detail.data?.data,
		forecast: forecast.data?.data,
		provinces: provinces.data,
		boundary,
		attribution: detail.data?.attribution,
		empty: err instanceof ApiError && err.status === 404,
		failed: detail.isError && !(
			err instanceof ApiError && err.status === 404),
		unauthorized: err instanceof ApiError && err.status === 401,
		loading: detail.isPending,
	};
}

function Note({ children }: { children: string }) {
	return <p className="p-4 text-sm text-slate-600">{children}</p>;
}

type Data = ReturnType<typeof useCityData>;

/** The place the visitor searched for, from the address. */
function useSpot(): Spot | null {
	const [params] = useSearchParams();
	const lat = Number(params.get('lat'));
	const lon = Number(params.get('lon'));
	const name = params.get('nama') ?? '';
	return useMemo(
		() => params.get('lat') && params.get('lon')
			&& Number.isFinite(lat) && Number.isFinite(lon)
			? { lat, lon, name: name || 'tempat yang dicari' }
			: null,
		[params, lat, lon, name],
	);
}

/** Which of the city's points lies closest to the spot. */
function useFound(d: Data, spot: Spot | null): Found | undefined {
	return useMemo(() => {
		const near = spot && d.detail
			? nearestOf(d.detail.points, [spot.lat, spot.lon])
			: null;
		return spot && near ? {
			name: spot.name, km: near.km, code: near.item.code,
			village: near.item.village || near.item.code,
		} : undefined;
	}, [spot, d.detail]);
}

/** The side panel: the city, or why there is none. */
function Side({ code, d, found }: {
	code: string; d: Data; found?: Found;
}) {
	return (
		<aside className="w-[380px] overflow-y-auto border-l
			border-slate-200 bg-white">
			{d.detail && (
				<CityPanel
					province={code}
					detail={d.detail}
					forecast={d.forecast}
					found={found}
				/>
			)}
			{d.loading && <Note>Memuat…</Note>}
			{d.empty && <Note>Belum ada data untuk wilayah ini.</Note>}
			{d.failed && (
				<Note>Gagal memuat data. Pastikan API hare jalan.</Note>
			)}
		</aside>
	);
}

/** One city on a satellite map, with its forecast points. */
export default function CityPage() {
	const { code = '', city = '' } = useParams();
	const navigate = useNavigate();
	const d = useCityData(code, city);
	const spot = useSpot();
	const found = useFound(d, spot);
	const session = useSession(d.unauthorized);
	const list = d.provinces?.data;

	return (
		<div className="flex h-screen flex-col bg-slate-100
			text-slate-900">
			<Header
				provinces={list}
				updated={d.detail?.city.observed_at}
				username={session.username}
				isAdmin={session.isAdmin}
				onPick={(c) => navigate(`/provinsi/${c}`)}
				onLogout={session.logout}
			/>
			<div className="flex min-h-0 flex-1">
				<section className="relative flex-1">
					<PointMap
						boundary={d.boundary}
						points={d.detail?.points ?? []}
						spot={spot}
						hit={found?.code}
					/>
				</section>
				<Side code={code} d={d} found={found} />
			</div>
			<footer className="border-t border-slate-200 bg-white px-4
				py-1 text-xs text-slate-500">
				{d.attribution ?? ATTRIBUTION}
			</footer>
		</div>
	);
}
