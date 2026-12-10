import { useEffect, useRef } from 'react';
import { Map as MapLibre, setWorkerUrl } from 'maplibre-gl';
import type {
	ExpressionSpecification,
	GeoJSONSource,
} from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?url';
import { boundsOf, NO_DATA, TEMP_STOPS } from './geo';
import type { FeatureCollection } from './geo';

// MapLibre looks for its worker next to itself, which breaks once
// the bundler moves the library. Point it at the worker file.
setWorkerUrl(workerUrl);

/** What the pointer is over, for the floating label. */
export interface HoverInfo {
	name: string;
	temp: number | null;
}

interface Props {
	data: FeatureCollection;
	/** Changes when the view should refit, e.g. the province code. */
	fitKey: string;
	selected: string | null;
	onSelect: (_code: string) => void;
	onHover: (_info: HoverInfo | null) => void;
}

type Ref<T> = { current: T };

const INDONESIA: [[number, number], [number, number]] = [
	[94.5, -11.5],
	[141.5, 6.5],
];

/** Fill color by temp_c; grey when the region has no data. */
const COLOR = [
	'case',
	['==', ['typeof', ['get', 'temp_c']], 'number'],
	[
		'interpolate',
		['linear'],
		['get', 'temp_c'],
		...TEMP_STOPS.flat(),
	],
	NO_DATA,
] as unknown as ExpressionSpecification;

function selectedFilter(selected: string | null) {
	return ['==', ['get', 'code'], selected ?? ''] as
		ExpressionSpecification;
}

function bindEvents(m: MapLibre, live: Ref<Props>) {
	m.on('click', 'regions-fill', (e) => {
		const f = e.features?.[0];
		if (f) {
			live.current.onSelect(String(f.properties.code));
		}
	});
	m.on('mousemove', 'regions-fill', (e) => {
		const f = e.features?.[0];
		const t = f?.properties.temp_c;
		m.getCanvas().style.cursor = f ? 'pointer' : '';
		live.current.onHover(f ? {
			name: String(f.properties.name),
			temp: typeof t === 'number' ? t : null,
		} : null);
	});
	m.on('mouseleave', 'regions-fill', () => {
		m.getCanvas().style.cursor = '';
		live.current.onHover(null);
	});
}

function addRegions(m: MapLibre, live: Ref<Props>) {
	const p = live.current;
	m.addSource('regions', { type: 'geojson', data: p.data as never });
	m.addLayer({
		id: 'regions-fill',
		type: 'fill',
		source: 'regions',
		paint: { 'fill-color': COLOR, 'fill-opacity': 0.9 },
	});
	m.addLayer({
		id: 'regions-line',
		type: 'line',
		source: 'regions',
		paint: { 'line-color': '#475569', 'line-width': 0.6 },
	});
	m.addLayer({
		id: 'regions-selected',
		type: 'line',
		source: 'regions',
		paint: { 'line-color': '#0f172a', 'line-width': 2.5 },
		filter: selectedFilter(p.selected),
	});
	bindEvents(m, live);
}

function fit(m: MapLibre, p: Props, fitted: Ref<string>) {
	const b = boundsOf(p.data);
	if (!b || fitted.current === p.fitKey) {
		return;
	}
	fitted.current = p.fitKey;
	m.fitBounds(b, { padding: 40, duration: 500 });
}

/** Choropleth of Indonesian regions colored by temperature. */
export default function WeatherMap(props: Props) {
	const box = useRef<HTMLDivElement>(null);
	const map = useRef<MapLibre | null>(null);
	const ready = useRef(false);
	const fitted = useRef('');
	const live = useRef(props);

	// handlers read the latest props through this ref
	useEffect(() => {
		live.current = props;
	});

	useEffect(() => {
		const m = new MapLibre({
			container: box.current as HTMLDivElement,
			style: {
				version: 8,
				sources: {},
				layers: [{
					id: 'sea',
					type: 'background',
					paint: { 'background-color': '#e8f0f5' },
				}],
			},
			bounds: INDONESIA,
			attributionControl: false,
			dragRotate: false,
		});
		map.current = m;
		m.on('load', () => {
			addRegions(m, live);
			ready.current = true;
			fit(m, live.current, fitted);
		});
		return () => {
			ready.current = false;
			map.current = null;
			m.remove();
		};
	}, []);

	useEffect(() => {
		const m = map.current;
		if (!m || !ready.current) {
			return;
		}
		const src = m.getSource('regions') as GeoJSONSource;
		src.setData(props.data as never);
		fit(m, props, fitted);
	}, [props.data, props.fitKey]);

	useEffect(() => {
		const m = map.current;
		if (m && ready.current) {
			m.setFilter(
				'regions-selected',
				selectedFilter(props.selected),
			);
		}
	}, [props.selected]);

	// maplibre-gl.css sets position on its own container and wins
	// over Tailwind, so the sized wrapper is a separate element.
	return (
		<div className="absolute inset-0">
			<div ref={box} className="h-full w-full" />
		</div>
	);
}
