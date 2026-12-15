import { control, tileLayer } from 'leaflet';
import type { Map as LMap } from 'leaflet';

const SATELLITE =
	'https://server.arcgisonline.com/ArcGIS/rest/services/'
	+ 'World_Imagery/MapServer/tile/{z}/{y}/{x}';
const STREETS = 'https://tile.openstreetmap.org/{z}/{x}/{y}.png';

export type Base = 'Satelit' | 'Peta';

/** Put the satellite and street layers on a map, with a switch. */
export function addBaseLayers(m: LMap, first: Base) {
	const satellite = tileLayer(SATELLITE, {
		maxZoom: 18,
		attribution: 'Citra: Esri, Maxar, Earthstar Geographics',
	});
	const streets = tileLayer(STREETS, {
		maxZoom: 19,
		attribution: '© OpenStreetMap contributors',
	});
	(first === 'Satelit' ? satellite : streets).addTo(m);
	control.layers({ Satelit: satellite, Peta: streets }).addTo(m);
}
