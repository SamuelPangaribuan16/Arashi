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

/** A card that is always open, and where its point lies. */
interface Placed {
	box: HTMLElement;
	lat: number;
	lon: number;
}

interface Rect {
	x1: number;
	x2: number;
	y1: number;
	y2: number;
}

const GAP = 3;

function covers(a: Rect, b: Rect): boolean {
	return a.x1 < b.x2 && a.x2 > b.x1 && a.y1 < b.y2 && a.y2 > b.y1;
}

/** Move a rectangle below whatever it covers. */
function clear(r: Rect, done: Rect[]): Rect {
	const h = r.y2 - r.y1;
	let y = r.y1;
	for (let i = 0; i < done.length; i++) {
		const at = { ...r, y1: y, y2: y + h };
		const hit = done.find((d) => covers(at, d));
		if (!hit) {
			break;
		}
		y = hit.y2 + GAP;
	}
	return { ...r, y1: y, y2: y + h };
}

/** Push cards down so that none of them covers another. */
function spread(m: LMap, cards: Placed[]) {
	const done: Rect[] = [];
	cards
		.map((c) => ({
			c, p: m.latLngToContainerPoint([c.lat, c.lon]),
		}))
		.sort((a, b) => a.p.y - b.p.y)
		.forEach(({ c, p }) => {
			const x1 = p.x + 12;
			const y1 = p.y - 22;
			const r = clear({
				x1, x2: x1 + c.box.offsetWidth,
				y1, y2: y1 + c.box.offsetHeight,
			}, done);
			done.push(r);
			c.box.style.top = `${r.y1 - p.y}px`;
		});
}

/** A dot, with a card beside it that is always open. */
function card(p: PointItem, hit: boolean): [HTMLElement, HTMLElement] {
	const el = document.createElement('div');
	el.className = hit ? 'pt pt-hit' : 'pt';
	const dot = document.createElement('span');
	dot.className = 'pt-dot';
	dot.style.background = tempColor(p.temp_c);
	const box = document.createElement('div');
	box.className = 'pt-card';
	box.append(
		line(p.village || p.code, 'pt-name'),
		temp(p),
		line(
			`${fmt(p.humidity, '%')} · ${fmt(p.wind_ms, 'm/s')}`
			+ ` · ${fmt(p.rain_mm, 'mm')}`,
			'pt-s',
		),
	);
	el.append(dot, box);
	return [el, box];
}

/** The temperature, and the condition that goes with it. */
function temp(p: PointItem): HTMLElement {
	const el = line(fmt(p.temp_c, '°C'), 'pt-t');
	const more = document.createElement('span');
	more.className = 'pt-c';
	more.textContent = ` · ${p.condition || '–'}`;
	el.append(more);
	return el;
}

/** A pin with the name of the place that was looked for. */
function spotMark(spot: Spot): HTMLElement {
	const el = document.createElement('div');
	el.className = 'pt-spot';
	el.append(line(spot.name, 'pt-spot-name'));
	return el;
}

function draw(m: LMap, p: Props, cards: Placed[]): LayerGroup {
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
		const [html, box] = card(pt, pt.code === p.hit);
		const icon = divIcon({
			className: 'pt-icon', html, iconSize: [0, 0],
		});
		marker([pt.lat, pt.lon], { icon, keyboard: false })
			.addTo(group);
		cards.push({ box, lat: pt.lat, lon: pt.lon });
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
		m.fitBounds(box, {
			paddingTopLeft: [40, 40],
			paddingBottomRight: [150, 70],
			animate: false,
		});
	}
	spread(m, cards);
	return group;
}

/** Satellite map of one city with its forecast points. */
export default function PointMap(props: Props) {
	const box = useRef<HTMLDivElement>(null);
	const map = useRef<LMap | null>(null);
	const drawn = useRef<LayerGroup | null>(null);
	const cards = useRef<Placed[]>([]);
	const live = useRef(props);

	const redraw = (m: LMap) => {
		drawn.current?.remove();
		cards.current = [];
		drawn.current = draw(m, live.current, cards.current);
	};

	useEffect(() => {
		live.current = props;
	});

	useEffect(() => {
		const m = newMap(box.current as HTMLElement);
		m.on('zoomend', () => spread(m, cards.current));
		// a turned phone or a resized window: draw it again
		m.on('resize', () => redraw(m));
		map.current = m;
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
		redraw(m);
	}, [props.boundary, props.points, props.spot, props.hit]);

	return (
		<div className="absolute inset-0">
			<div ref={box} className="h-full w-full" />
		</div>
	);
}
