import { useMemo } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
	ATTRIBUTION,
	fetchCities,
	fetchGeo,
	fetchProvinces,
} from './api';
import { ApiError } from './api';
import type { CityItem, ProvinceItem } from './api';
import { EMPTY, mergeWeather } from './geo';
import { useSession } from './auth';
import Legend from './Legend';
import Header from './Header';
import { CityList, ProvinceHead, ProvinceList } from './Sidebar';
import WeatherMap from './WeatherMap';

const REFRESH = 10 * 60 * 1000;

/** Server data for the national map, or for one province. */
function useMapData(code?: string) {
	const provinces = useQuery({
		queryKey: ['provinces'],
		queryFn: fetchProvinces,
		refetchInterval: REFRESH,
	});
	const cities = useQuery({
		queryKey: ['cities', code],
		queryFn: () => fetchCities(code ?? ''),
		enabled: !!code,
		refetchInterval: REFRESH,
	});
	const geo = useQuery({
		queryKey: ['geo', code ?? 'provinces'],
		queryFn: () => fetchGeo(
			code ? `cities/${code}.geojson` : 'provinces.geojson'),
		staleTime: Infinity,
	});
	const items = code ? cities.data?.data : provinces.data?.data;
	const data = useMemo(
		() => mergeWeather(geo.data ?? EMPTY, items ?? []),
		[geo.data, items],
	);
	return {
		data,
		provinces: provinces.data,
		cities: cities.data,
		failed: provinces.isError || cities.isError || geo.isError,
		unauthorized: [provinces.error, cities.error].some(
			(e) => e instanceof ApiError && e.status === 401),
		loading: provinces.isPending || geo.isPending,
	};
}

function Status({ failed, loading }: Record<string, boolean>) {
	if (failed) {
		return (
			<p className="p-4 text-sm text-red-600">
				Gagal memuat data. Pastikan API hare berjalan.
			</p>
		);
	}
	if (loading) {
		return <p className="p-4 text-sm text-slate-500">Memuat…</p>;
	}
	return null;
}

interface AsideProps {
	code?: string;
	province?: ProvinceItem;
	provinces?: ProvinceItem[];
	cities?: CityItem[];
	failed: boolean;
	loading: boolean;
	onPick: (_code: string) => void;
}

function Aside(p: AsideProps) {
	return (
		<aside className="w-[380px] overflow-y-auto border-l
			border-slate-200 bg-white">
			{p.code && (
				<ProvinceHead code={p.code} province={p.province} />
			)}
			<Status failed={p.failed} loading={p.loading} />
			{!p.code && p.provinces && (
				<ProvinceList items={p.provinces} onPick={p.onPick} />
			)}
			{p.code && p.cities && (
				<CityList items={p.cities} onPick={p.onPick} />
			)}
		</aside>
	);
}

/** Picking opens a province, or the city view inside a province. */
function useOpen(code?: string) {
	const navigate = useNavigate();
	return (c: string) => navigate(
		code ? `/provinsi/${code}/kabupaten/${c}` : `/provinsi/${c}`);
}

/** National map, or the cities of one province when :code is set. */
export default function MapPage() {
	const { code } = useParams();
	const navigate = useNavigate();
	const pick = useOpen(code);
	const d = useMapData(code);
	const session = useSession(d.unauthorized);
	const list = d.provinces?.data;
	const province = list?.find((p) => p.code === code);

	return (
		<div className="flex h-screen flex-col bg-slate-100
			text-slate-900">
			<Header
				provinces={list}
				updated={province?.observed_at}
				username={session.username}
				isAdmin={session.isAdmin}
				onPick={(c) => navigate(`/provinsi/${c}`)}
				onLogout={session.logout}
			/>
			<div className="flex min-h-0 flex-1">
				<section className="relative flex-1">
					<WeatherMap
						data={d.data}
						fitKey={code ?? 'national'}
						selected={null}
						onSelect={pick}
					/>
					<div className="absolute bottom-3 left-3 z-[1000]">
						<Legend />
					</div>
				</section>
				<Aside
					code={code}
					province={province}
					provinces={list}
					cities={d.cities?.data}
					failed={d.failed}
					loading={d.loading}
					onPick={pick}
				/>
			</div>
			<footer className="border-t border-slate-200 bg-white px-4
				py-1 text-xs text-slate-500">
				{d.provinces?.attribution ?? ATTRIBUTION}
			</footer>
		</div>
	);
}
