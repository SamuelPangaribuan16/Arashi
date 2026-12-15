import { useEffect, useRef } from 'react';
import {
	divIcon, geoJSON, layerGroup, map as createMap, marker,
} from 'leaflet';
import type {
	GeoJSON, LayerGroup, Map as LMap, Marker, Path,
} from 'leaflet';
import type { GeoJsonObject } from 'geojson';
import 'leaflet/dist/leaflet.css';
import { boundsOf, labelOf, tempColor } from './geo';
import type { Feature, FeatureCollection, Label } from './geo';
import { fmt } from './format';
import { addBaseLayers } from './tiles';

interface Props {
	data: FeatureCollection;
	/** Changes when the view should refit, e.g. the province code. */
	fitKey: string;
	selected: string | null;
	onSelect: (_code: string) => void;
}

interface Drawn {
	regions: GeoJSON;
	names: LayerGroup;
	labels: Array<Label & { mark: Marker }>;
}

type Live = { current: Props };
type Mode = 'base' | 'hover' | 'sel';

const INDONESIA: [[number, number], [number, number]] = [
	[-16, 90], [10, 146],
];
const ATTRIBUTION =
	'Batas wilayah: cahyadsn/wilayah (MIT), disederhanakan';

function styleOf(f: Feature, mode: Mode) {
	const fill = tempColor(f.properties.temp_c as number | null);
	if (mode === 'base') {
		return {
			color: '#ffffff', weight: 1,
			fillColor: fill, fillOpacity: 0.6,
		};
	}
	return {
		color: '#0f172a', weight: mode === 'sel' ? 3 : 2,
		fillColor: fill, fillOpacity: mode === 'sel' ? 0.85 : 0.75,
	};
}

function newMap(el: HTMLElement): LMap {
	const m = createMap(el, {
		minZoom: 3, maxZoom: 12, zoomSnap: 0.25,
		maxBounds: INDONESIA, maxBoundsViscosity: 0.8,
	});
	m.setView([-2.5, 118], 4);
	addBaseLayers(m, 'Peta');
	m.attributionControl.addAttribution(ATTRIBUTION);
	return m;
}

function bindFeature(f: Feature, layer: Path, live: Live) {
	const p = f.properties;
	const code = String(p.code);
	const temp = p.temp_c as number | null;
	layer.bindTooltip(`${p.name} · ${fmt(temp, '°C')}`, {
		sticky: true, className: 'tip',
		direction: 'top', offset: [0, -4],
	});
	layer.on({
		mouseover: () => {
			if (live.current.selected !== code) {
				layer.setStyle(styleOf(f, 'hover'));
			}
		},
		mouseout: () => {
			if (live.current.selected !== code) {
				layer.setStyle(styleOf(f, 'base'));
			}
		},
		click: () => live.current.onSelect(code),
	});
}

function nameMark(l: Label): Marker {
	const el = document.createElement('span');
	el.className = 'lbl-t';
	el.textContent = l.name;
	const icon = divIcon({
		className: 'lbl', html: el, iconSize: [0, 0],
	});
	return marker([l.lat, l.lng], {
		icon, interactive: false, keyboard: false,
	});
}

function draw(m: LMap, data: FeatureCollection, live: Live): Drawn {
	const regions = geoJSON(data as unknown as GeoJsonObject, {
		style: (f) => styleOf(f as unknown as Feature, 'base'),
		onEachFeature: (f, layer) => bindFeature(
			f as unknown as Feature, layer as Path, live),
	}).addTo(m);
	const names = layerGroup().addTo(m);
	const labels = data.features
		.map(labelOf)
		.filter((l): l is Label => l !== null)
		.sort((a, b) => b.size - a.size)
		.map((l) => ({ ...l, mark: nameMark(l) }));
	labels.forEach((l) => names.addLayer(l.mark));
	return { regions, names, labels };
}

interface Box { x1: number; x2: number; y1: number; y2: number }

function overlaps(a: Box, b: Box): boolean {
	return a.x1 < b.x2 && a.x2 > b.x1 && a.y1 < b.y2 && a.y2 > b.y1;
}

/** Show names biggest first; hide any that would collide. */
function relabel(m: LMap, d: Drawn | null) {
	if (!d) {
		return;
	}
	const size = m.getSize();
	const placed: Box[] = [];
	d.labels.forEach((l) => {
		const c = m.latLngToContainerPoint([l.lat, l.lng]);
		const w = l.name.length * 5.9 + 6;
		const r = {
			x1: c.x - w / 2, x2: c.x + w / 2,
			y1: c.y - 8, y2: c.y + 8,
		};
		const seen = r.x2 > 0 && r.x1 < size.x
			&& r.y2 > 0 && r.y1 < size.y;
		const hide = !seen || placed.some((p) => overlaps(r, p));
		l.mark.getElement()?.classList.toggle('off', hide);
		if (!hide) {
			placed.push(r);
		}
	});
}

function restyle(d: Drawn | null, selected: string | null) {
	d?.regions.eachLayer((layer) => {
		const path = layer as Path & { feature: Feature };
		const on = String(path.feature.properties.code) === selected;
		path.setStyle(styleOf(path.feature, on ? 'sel' : 'base'));
		if (on) {
			path.bringToFront();
		}
	});
}

function fit(m: LMap, p: Props, fitted: { current: string }) {
	const b = boundsOf(p.data);
	if (!b || fitted.current === p.fitKey) {
		return;
	}
	fitted.current = p.fitKey;
	m.fitBounds([[b[0][1], b[0][0]], [b[1][1], b[1][0]]], {
		padding: [16, 16], animate: false,
	});
}

/** Choropleth of Indonesian regions colored by temperature. */
export default function WeatherMap(props: Props) {
	const box = useRef<HTMLDivElement>(null);
	const map = useRef<LMap | null>(null);
	const drawn = useRef<Drawn | null>(null);
	const fitted = useRef('');
	const live = useRef(props);

	// handlers read the latest props through this ref
	useEffect(() => {
		live.current = props;
	});

	useEffect(() => {
		const m = newMap(box.current as HTMLElement);
		m.on('zoomend moveend', () => relabel(m, drawn.current));
		// a turned phone or a resized window: fit the map again
		m.on('resize', () => fit(m, live.current, { current: '' }));
		map.current = m;
		return () => {
			m.remove();
			map.current = null;
			drawn.current = null;
			fitted.current = '';
		};
	}, []);

	useEffect(() => {
		const m = map.current;
		if (!m) {
			return;
		}
		drawn.current?.regions.remove();
		drawn.current?.names.remove();
		drawn.current = draw(m, props.data, live);
		restyle(drawn.current, props.selected);
		fit(m, props, fitted);
		relabel(m, drawn.current);
	}, [props.data, props.fitKey]);

	useEffect(() => {
		restyle(drawn.current, props.selected);
	}, [props.selected]);

	// the wrapper is sized by Tailwind; leaflet gets a plain child
	return (
		<div className="absolute inset-0">
			<div ref={box} className="h-full w-full" />
		</div>
	);
}
