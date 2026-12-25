import * as React from 'react';
import {
    ApolloClient,
    ApolloLink,
    ApolloProvider as Provider,
    HttpLink,
    InMemoryCache,
    NormalizedCacheObject,
} from '@apollo/client';

export const createApolloClient = (link: ApolloLink = new HttpLink({uri: './graphql'})) =>
    new ApolloClient({
        link,
        cache: new InMemoryCache(),
    });

const ResetSessionContext = React.createContext<() => void>(() => undefined);

/** Discard all client-side data for the current session and remount the app with a fresh client. */
export const useResetSession = () => React.useContext(ResetSessionContext);

export const ApolloProvider: React.FC<React.PropsWithChildren<{createClient?: () => ApolloClient<NormalizedCacheObject>}>> = ({
    children,
    createClient = createApolloClient,
}) => {
    const [session, setSession] = React.useState(() => ({id: 0, client: createClient()}));
    const resetSession = React.useCallback(() => setSession((s) => ({id: s.id + 1, client: createClient()})), [createClient]);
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
            <Provider key={session.id} client={session.client}>
                {children}
            </Provider>
        </ResetSessionContext.Provider>
    );
};
