import { useNavigate } from 'react-router-dom';
import { fetchNearest } from './api';

/**
 * Takes the visitor to the city of the forecast point closest to a
 * spot; the spot rides along in the address.
 */
export function useLocate() {
	const navigate = useNavigate();
	async function locate(lat: number, lon: number, name: string) {
		const { data: n } = await fetchNearest(lat, lon);
		const q = new URLSearchParams({
			lat: String(lat), lon: String(lon), nama: name,
		});
		navigate(`/provinsi/${n.province.code}`
			+ `/kabupaten/${n.city.code}?${q}`);
	}
	return locate;
}
