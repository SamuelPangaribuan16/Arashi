import { useEffect } from 'react';
import {
	useMutation, useQuery, useQueryClient,
} from '@tanstack/react-query';
import { fetchMe, logout } from './api';

/** Who is logged in: a user, or null; an error when the API is down. */
export function useMe() {
	return useQuery({
		queryKey: ['me'],
		queryFn: fetchMe,
		retry: false,
		staleTime: 60 * 1000,
	});
}

/**
 * Username and logout for the page. When `expired` says the server
 * turned a request down for lack of a session, re-check who we are.
 */
export function useSession(expired: boolean) {
	const client = useQueryClient();
	const me = useMe();

	useEffect(() => {
		if (expired) {
			client.invalidateQueries({ queryKey: ['me'] });
		}
	}, [expired, client]);

	const out = useMutation({
		mutationFn: logout,
		onSettled: () => client.setQueryData(['me'], null),
	});
	return {
		username: me.data?.username,
		isAdmin: me.data?.role === 'admin',
		logout: () => out.mutate(),
	};
}
