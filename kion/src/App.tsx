import { Route, Routes } from 'react-router-dom';
import LoginPage from './LoginPage';
import MapPage from './MapPage';
import RequireAuth from './RequireAuth';

const page = (
	<RequireAuth>
		<MapPage />
	</RequireAuth>
);

/** Routes: login, the national map, one province's cities. */
export default function App() {
	return (
		<Routes>
			<Route path="/masuk" element={<LoginPage />} />
			<Route path="/" element={page} />
			<Route path="/provinsi/:code" element={page} />
		</Routes>
	);
}
