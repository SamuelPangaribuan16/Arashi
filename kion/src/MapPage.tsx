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
import { oldest } from './format';
import { EMPTY, mergeWeather } from './geo';
import { useSession } from './auth';
import Legend from './Legend';
import Crumbs, { provinceTrail } from './Crumbs';
import Header from './Header';
import Layout from './Layout';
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
		<>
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
		</>
	);
}

/** Picking opens a province, or the city view inside a province. */
/** The oldest crawl behind what the map shows. */
function fetchedOf(
	list?: ProvinceItem[], province?: ProvinceItem,
): string | undefined {
	return province
		? province.fetched_at
		: oldest((list ?? []).map((p) => p.fetched_at));
}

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
		<Layout
			crumbs={(
				<Crumbs
					items={provinceTrail(code, province?.name)}
				/>
			)}
			header={(
				<Header
					provinces={list}
					fetched={fetchedOf(list, province)}
					username={session.username}
					isAdmin={session.isAdmin}
					onPick={(c) => navigate(`/provinsi/${c}`)}
					onLogout={session.logout}
				/>
			)}
			map={(
				<WeatherMap
					data={d.data}
					fitKey={code ?? 'national'}
					selected={null}
					onSelect={pick}
				/>
			)}
			legend={<Legend />}
			footer={d.provinces?.attribution ?? ATTRIBUTION}
		>
			<Aside
				code={code}
				province={province}
				provinces={list}
				cities={d.cities?.data}
				failed={d.failed}
				loading={d.loading}
				onPick={pick}
			/>
		</Layout>
	);
}
