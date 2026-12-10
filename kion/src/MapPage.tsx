import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
	ATTRIBUTION,
	fetchCities,
	fetchGeo,
	fetchProvinces,
} from './api';
import type { CityItem, ProvinceItem } from './api';
import { EMPTY, mergeWeather } from './geo';
import { fmt, wib } from './format';
import Legend from './Legend';
import { CityList, ProvinceList } from './Sidebar';
import WeatherMap from './WeatherMap';
import type { HoverInfo } from './WeatherMap';

const REFRESH = 10 * 60 * 1000;
const LABEL =
	'absolute left-3 top-3 rounded bg-white/90 px-2 py-1 '
	+ 'text-sm shadow';
const FOOTER =
	'border-t border-slate-200 px-4 py-1 text-xs text-slate-500';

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

function Header({ updated }: { updated?: string }) {
	return (
		<header className="border-b border-slate-200 px-4 py-2">
			<h1 className="text-lg font-semibold">
				Arashi · Cuaca Indonesia
			</h1>
			<p className="text-xs text-slate-500">
				Prakiraan cuaca BMKG
				{updated && ` · diperbarui ${wib(updated)}`}
			</p>
		</header>
	);
}

interface HeadProps {
	code: string;
	province?: ProvinceItem;
}

function ProvinceHead({ code, province }: HeadProps) {
	return (
		<div className="border-b px-3 py-2">
			<Link to="/" className="text-sm text-blue-600">
				← Seluruh Indonesia
			</Link>
			<h2 className="text-lg font-semibold">
				{province?.name ?? code}
			</h2>
			{province && (
				<p className="text-xs text-slate-500">
					rata-rata {fmt(province.temp_c, '°C')}
					{' '}dari {province.cities} kota/kabupaten
				</p>
			)}
		</div>
	);
}

function Status({ failed, loading }: Record<string, boolean>) {
	if (failed) {
		return (
			<p className="p-3 text-sm text-red-600">
				Gagal memuat data. Pastikan API hare berjalan.
			</p>
		);
	}
	if (loading) {
		return <p className="p-3 text-sm text-slate-500">Memuat…</p>;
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
		<aside className="w-80 overflow-y-auto border-r">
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

/** National map, or the cities of one province when :code is set. */
export default function MapPage() {
	const { code } = useParams();
	const navigate = useNavigate();
	const [hover, setHover] = useState<HoverInfo | null>(null);
	const [city, setCity] = useState<string | null>(null);
	const d = useMapData(code);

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
	const province = d.provinces?.data.find((p) => p.code === code);

	return (
		<div className="flex h-screen flex-col text-slate-800">
			<Header updated={province?.observed_at} />
			<div className="flex min-h-0 flex-1">
				<Aside
					code={code}
					province={province}
					provinces={d.provinces?.data}
					cities={d.cities?.data}
					city={city}
					failed={d.failed}
					loading={d.loading}
					onPick={select}
				/>
				<section className="relative flex-1">
					<WeatherMap
						data={d.data}
						fitKey={code ?? 'national'}
						selected={city}
						onSelect={select}
						onHover={setHover}
					/>
					{hover && (
						<div className={LABEL}>
							{hover.name} · {fmt(hover.temp, '°C')}
						</div>
					)}
					<div className="absolute bottom-3 left-3">
						<Legend />
					</div>
				</section>
			</div>
			<footer className={FOOTER}>
				{d.provinces?.attribution ?? ATTRIBUTION}
			</footer>
		</div>
	);
}
