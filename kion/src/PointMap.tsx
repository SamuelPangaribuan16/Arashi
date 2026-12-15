import { useEffect, useRef } from 'react';
import {
	divIcon, geoJSON, layerGroup, map as createMap, marker,
} from 'leaflet';
import type { GeoJSON, LayerGroup, Map as LMap } from 'leaflet';
import type { GeoJsonObject } from 'geojson';
import 'leaflet/dist/leaflet.css';
import type { PointItem } from './api';
import { fmt } from './format';
import { tempColor } from './geo';
import type { FeatureCollection } from './geo';
import { addBaseLayers } from './tiles';

/** A place the visitor looked for. */
export interface Spot {
	lat: number;
	lon: number;
	name: string;
}

interface Props {
	/** The outline of the city; empty when unknown. */
	boundary: FeatureCollection;
	points: PointItem[];
	spot?: Spot | null;
	/** Code of the point closest to the spot. */
	hit?: string;
}

function newMap(el: HTMLElement): LMap {
	const m = createMap(el, { minZoom: 4, maxZoom: 18 });
	m.setView([-2.5, 118], 5);
	addBaseLayers(m, 'Satelit');
	return m;
}

function line(text: string, className: string): HTMLElement {
	const el = document.createElement('div');
	el.className = className;
	el.textContent = text;
	return el;
}

/** A dot, with a card beside it that is always open. */
function card(p: PointItem, hit: boolean): HTMLElement {
	const el = document.createElement('div');
	el.className = hit ? 'pt pt-hit' : 'pt';
	const dot = document.createElement('span');
	dot.className = 'pt-dot';
	dot.style.background = tempColor(p.temp_c);
	const box = document.createElement('div');
	box.className = 'pt-card';
	box.append(
		line(p.village || p.code, 'pt-name'),
		line(`${fmt(p.temp_c, '°C')} · ${p.condition || '–'}`, 'pt-t'),
		line(
			`${fmt(p.humidity, '%')} · ${fmt(p.wind_ms, 'm/s')}`
			+ ` · ${fmt(p.rain_mm, 'mm')}`,
			'pt-s',
		),
	);
	el.append(dot, box);
	return el;
}

/** A pin with the name of the place that was looked for. */
function spotMark(spot: Spot): HTMLElement {
	const el = document.createElement('div');
	el.className = 'pt-spot';
	el.append(line(spot.name, 'pt-spot-name'));
	return el;
}

function draw(m: LMap, p: Props): LayerGroup {
	const group = layerGroup().addTo(m);
	const outline: GeoJSON = geoJSON(
		p.boundary as unknown as GeoJsonObject,
		{
			style: () => ({
				color: '#fde047', weight: 3, fill: false,
			}),
		},
	).addTo(group);
	const spots: Array<[number, number]> = [];
	p.points.forEach((pt) => {
		if (pt.lat === null || pt.lon === null) {
			return;
		}
		const icon = divIcon({
			className: 'pt-icon', html: card(pt, pt.code === p.hit),
			iconSize: [0, 0],
		});
		marker([pt.lat, pt.lon], { icon, keyboard: false })
			.addTo(group);
		spots.push([pt.lat, pt.lon]);
	});
	if (p.spot) {
		const icon = divIcon({
			className: 'pt-icon', html: spotMark(p.spot),
			iconSize: [0, 0],
		});
		marker([p.spot.lat, p.spot.lon], { icon, keyboard: false })
			.addTo(group);
		spots.push([p.spot.lat, p.spot.lon]);
	}
	const box = outline.getBounds();
	spots.forEach((s) => box.extend(s));
	if (box.isValid()) {
		m.fitBounds(box, { padding: [60, 60], animate: false });
	}
	return group;
}

/** Satellite map of one city with its forecast points. */
export default function PointMap(props: Props) {
	const box = useRef<HTMLDivElement>(null);
	const map = useRef<LMap | null>(null);
	const drawn = useRef<LayerGroup | null>(null);

	useEffect(() => {
		map.current = newMap(box.current as HTMLElement);
		return () => {
			map.current?.remove();
			map.current = null;
			drawn.current = null;
		};
	}, []);

	useEffect(() => {
		const m = map.current;
		if (!m) {
			return;
		}
		drawn.current?.remove();
		drawn.current = draw(m, props);
	}, [props.boundary, props.points, props.spot, props.hit]);

	return (
		<div className="absolute inset-0">
			<div ref={box} className="h-full w-full" />
		</div>
	);
}
