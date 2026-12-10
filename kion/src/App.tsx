import { Route, Routes } from 'react-router-dom';
import MapPage from './MapPage';

/** Routes: the national map and one province's cities. */
export default function App() {
	return (
		<Routes>
			<Route path="/" element={<MapPage />} />
			<Route path="/provinsi/:code" element={<MapPage />} />
		</Routes>
	);
}
