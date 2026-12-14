import { ApiError } from './api';

/** The server's reason, or that it cannot be reached. */
export function errorText(e: unknown): string {
	return e instanceof ApiError
		? e.message
		: 'Tidak bisa menghubungi server.';
}
