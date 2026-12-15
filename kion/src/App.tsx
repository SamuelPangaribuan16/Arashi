import { Route, Routes } from 'react-router-dom';
import AdminPage from './AdminPage';
import AuthPage from './AuthPage';
import CityPage from './CityPage';
import MapPage from './MapPage';
import PasswordPage from './PasswordPage';
import RequireAuth from './RequireAuth';

const signin = <AuthPage key="in" mode="login" />;
const signup = <AuthPage key="up" mode="register" />;
const page = (
	<RequireAuth>
		<MapPage />
	</RequireAuth>
);

const city = (
	<RequireAuth>
		<CityPage />
	</RequireAuth>
);

const password = (
	<RequireAuth temporary>
		<PasswordPage />
	</RequireAuth>
);
const admin = (
	<RequireAuth>
		<AdminPage />
	</RequireAuth>
);

/** Routes: account pages, the national map, a province, a city. */
export default function App() {
	return (
		<Routes>
			<Route path="/masuk" element={signin} />
			<Route path="/daftar" element={signup} />
			<Route path="/password" element={password} />
			<Route path="/admin" element={admin} />
			<Route path="/" element={page} />
			<Route path="/provinsi/:code" element={page} />
			<Route
				path="/provinsi/:code/kabupaten/:city"
				element={city}
			/>
		</Routes>
	);
}
