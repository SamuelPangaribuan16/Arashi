import { useEffect, useMemo, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
	ATTRIBUTION,
	fetchCities,
	fetchGeo,
	fetchProvinces,
} from './api';
import type { CityItem, ProvinceItem } from './api';
import { EMPTY, mergeWeather } from './geo';
import { wib } from './format';
import Legend from './Legend';
import SearchBox from './SearchBox';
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
		loading: provinces.isPending || geo.isPending,
	};
}

function Logo() {
	return (
		<svg viewBox="0 0 32 32" fill="none" className="h-6 w-6">
			<circle cx="16" cy="16" r="15" fill="#22d3ee" />
			<path
				d="M7 19c2-5 6-8 11-8 3 0 5 1 7 3"
				stroke="#0f172a" strokeWidth="2.2"
				strokeLinecap="round"
			/>
			<path
				d="M9 24c3-3 6-4 10-4 2 0 4 .6 5 1.4"
				stroke="#0f172a" strokeWidth="2.2"
				strokeLinecap="round" opacity=".6"
			/>
		</svg>
	);
}

interface HeaderProps {
	provinces?: ProvinceItem[];
	updated?: string;
	onPick: (_code: string) => void;
}

function Header({ provinces, updated, onPick }: HeaderProps) {
	return (
		<header className="flex items-center gap-4 bg-slate-900 px-4
			py-2 text-white">
			<h1 className="flex items-center gap-2 text-lg font-bold">
				<Logo />
				Arashi
			</h1>
			<SearchBox items={provinces ?? []} onPick={onPick} />
			<p className="ml-auto text-xs text-slate-300">
				Prakiraan cuaca BMKG
				{updated && ` · diperbarui ${wib(updated)}`}
			</p>
		</header>
	);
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
	city: string | null;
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
				<CityList
					items={p.cities}
					selected={p.city}
					onPick={p.onPick}
				/>
			)}
		</aside>
	);
}

/** Selected city; outside a province, picking opens a province. */
function useSelect(code?: string) {
	const navigate = useNavigate();
	const [city, setCity] = useState<string | null>(null);

	useEffect(() => {
		setCity(null);
	}, [code]);

	const select = (c: string) => {
		if (code) {
			setCity(c === city ? null : c);
		} else {
			navigate(`/provinsi/${c}`);
		}
	};
	const open = (c: string) => navigate(`/provinsi/${c}`);
	return { city, select, open };
}

/** National map, or the cities of one province when :code is set. */
export default function MapPage() {
	const { code } = useParams();
	const { city, select, open } = useSelect(code);
	const d = useMapData(code);
	const list = d.provinces?.data;
	const province = list?.find((p) => p.code === code);

	return (
		<div className="flex h-screen flex-col bg-slate-100
			text-slate-900">
			<Header
				provinces={list}
				updated={province?.observed_at}
				onPick={open}
			/>
			<div className="flex min-h-0 flex-1">
				<section className="relative flex-1">
					<WeatherMap
						data={d.data}
						fitKey={code ?? 'national'}
						selected={city}
						onSelect={select}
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
					city={city}
					failed={d.failed}
					loading={d.loading}
					onPick={select}
				/>
			</div>
			<footer className="border-t border-slate-200 bg-white px-4
				py-1 text-xs text-slate-500">
				{d.provinces?.attribution ?? ATTRIBUTION}
			</footer>
		</div>
	);
}
