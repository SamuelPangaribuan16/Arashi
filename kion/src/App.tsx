import { Route, Routes } from 'react-router-dom';
import AuthPage from './AuthPage';
import MapPage from './MapPage';
import RequireAuth from './RequireAuth';

const signin = <AuthPage key="in" mode="login" />;
const signup = <AuthPage key="up" mode="register" />;
const page = (
	<RequireAuth>
		<MapPage />
	</RequireAuth>
);

/** Routes: login, sign-up, the national map, one province's cities. */
export default function App() {
	return (
		<Routes>
			<Route path="/masuk" element={signin} />
			<Route path="/daftar" element={signup} />
			<Route path="/" element={page} />
			<Route path="/provinsi/:code" element={page} />
		</Routes>
	);
}
