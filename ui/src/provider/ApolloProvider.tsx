import * as React from 'react';
import {
    ApolloClient,
    ApolloLink,
    ApolloProvider as Provider,
    HttpLink,
    InMemoryCache,
    NormalizedCacheObject,
    from,
} from '@apollo/client';
import {onError} from '@apollo/client/link/error';
import {CurrentUser} from '../gql/user';
import {CurrentUserQuery} from '../gql/__generated__';
import {isUnauthenticated} from './session';
import {getProfileHeader} from './profileHeader';

const profileHeaderLink = new ApolloLink((operation, forward) => {
    const context = operation.getContext();
    const headers = (context.headers || {}) as Record<string, string>;
    const hasHeader = Object.keys(headers).some((key) => key.toLowerCase() === 'x-traggo-profile');
    if (!hasHeader) {
        const header = getProfileHeader();
        if (header) {
            operation.setContext({...context, headers: {...headers, 'X-Traggo-Profile': header}});
        }
    }
    return forward(operation);
});

export const createApolloClient = (
    link: ApolloLink = new HttpLink({uri: './graphql'}),
    onUnauthenticated: () => void = () => undefined
) =>
    new ApolloClient({
        link: from([
            onError(({graphQLErrors}) => {
                if (isUnauthenticated(graphQLErrors)) {
                    onUnauthenticated();
                }
            }),
            profileHeaderLink,
            link,
        ]),
        cache: new InMemoryCache(),
    });

/**
 * End an expired session by driving `CurrentUser` to `null` so the Router's session reset runs.
 * Does nothing when the cache has no signed-in user (anonymous, already ended, or old client).
 */
export const endExpiredSession = (client: ApolloClient<NormalizedCacheObject>): boolean => {
    const data = client.cache.readQuery<CurrentUserQuery>({query: CurrentUser});
    if (!data?.user) {
        return false;
    }
    client.cache.writeQuery({query: CurrentUser, data: {user: null}});
    return true;
};

const ResetSessionContext = React.createContext<() => void>(() => undefined);

/** Discard all client-side data for the current session and remount the app with a fresh client. */
export const useResetSession = () => React.useContext(ResetSessionContext);

type SessionExpiredContextValue = {expired: boolean; clearExpired: () => void};
const SessionExpiredContext = React.createContext<SessionExpiredContextValue>({
    expired: false,
    clearExpired: () => undefined,
});

/** Whether the session expired and the login page should show the expiry notice. */
export const useSessionExpired = () => React.useContext(SessionExpiredContext);

export const ApolloProvider: React.FC<
    React.PropsWithChildren<{createClient?: (onUnauthenticated: () => void) => ApolloClient<NormalizedCacheObject>}>
> = ({children, createClient = (cb) => createApolloClient(undefined, cb)}) => {
    const [expired, setExpired] = React.useState(false);
    const makeClient = React.useCallback(() => {
        const client: ApolloClient<NormalizedCacheObject> = createClient(() => {
            if (endExpiredSession(client)) {
                setExpired(true);
            }
        });
        return client;
    }, [createClient]);
    const [session, setSession] = React.useState(() => ({id: 0, client: makeClient()}));
    const resetSession = React.useCallback(() => setSession((s) => ({id: s.id + 1, client: makeClient()})), [makeClient]);
    const clearExpired = React.useCallback(() => setExpired(false), []);
    const expiredValue = React.useMemo(() => ({expired, clearExpired}), [expired, clearExpired]);
    // Dispose the previous client when it is replaced (and on unmount).
    React.useEffect(() => {
        const {client} = session;
        return () => {
            client.stop();
            client.clearStore().catch(() => undefined);
        };
    }, [session]);
    return (
        <ResetSessionContext.Provider value={resetSession}>
            <SessionExpiredContext.Provider value={expiredValue}>
                <Provider key={session.id} client={session.client}>
                    {children}
                </Provider>
            </SessionExpiredContext.Provider>
        </ResetSessionContext.Provider>
    );
};
