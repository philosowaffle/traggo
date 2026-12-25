import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, NormalizedCacheObject, Observable, useQuery} from '@apollo/client';
import {ApolloProvider, createApolloClient, useResetSession} from './ApolloProvider';
import {shouldResetSession} from './session';
import {Dashboards} from '../gql/dashboard';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

describe('shouldResetSession', () => {
    it.each([
        {prev: undefined, next: 1, expected: false},
        {prev: null, next: 1, expected: false},
        {prev: 1, next: 1, expected: false},
        {prev: 1, next: null, expected: true},
        {prev: 1, next: 2, expected: true},
        {prev: undefined, next: null, expected: false},
        {prev: null, next: null, expected: false},
    ])('prev=$prev next=$next -> $expected', ({prev, next, expected}) => {
        expect(shouldResetSession(prev, next)).toBe(expected);
    });
});

const flush = async () => {
    await act(async () => {
        await new Promise((resolve) => setTimeout(resolve, 0));
    });
};

const waitFor = async (assertion: () => void) => {
    let lastError: unknown;
    for (let i = 0; i < 50; i++) {
        try {
            assertion();
            return;
        } catch (error) {
            lastError = error;
        }
        await flush();
    }
    throw lastError;
};

const dashboardsFor = (user: 'A' | 'B') => [
    {
        __typename: 'Dashboard',
        id: user === 'A' ? 1 : 2,
        name: `${user} dashboard`,
        ranges: [],
        items: [],
    },
];

it('TestResetSession_NewUserNeverSeesPreviousData', async () => {
    let serverUser: 'A' | 'B' = 'A';
    const requests: string[] = [];
    const link = new ApolloLink((operation) => {
        requests.push(operation.operationName);
        return new Observable((observer) => {
            if (operation.operationName === 'Dashboards') {
                observer.next({data: {dashboards: dashboardsFor(serverUser)}});
                observer.complete();
            } else {
                observer.error(new Error(`unexpected operation ${operation.operationName}`));
            }
        });
    });

    const clients: ApolloClient<NormalizedCacheObject>[] = [];
    const createClient = () => {
        const client = createApolloClient(link);
        clients.push(client);
        return client;
    };

    let resetSession = () => undefined as void;
    const Probe = () => {
        resetSession = useResetSession();
        const {data} = useQuery(Dashboards);
        const names = data ? data.dashboards.map((dashboard: {name: string}) => dashboard.name).join(',') : '';
        return <div>{names}</div>;
    };

    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    try {
        act(() => {
            root.render(
                <ApolloProvider createClient={createClient}>
                    <Probe />
                </ApolloProvider>
            );
        });

        await waitFor(() => expect(container.textContent).toBe('A dashboard'));
        expect(clients).toHaveLength(1);
        const oldClient = clients[0];
        expect(oldClient.extract()).not.toEqual({});

        serverUser = 'B';
        act(() => resetSession());

        await waitFor(() => expect(container.textContent).toBe('B dashboard'));
        expect(clients).toHaveLength(2);
        const newClient = clients[1];
        expect(newClient).not.toBe(oldClient);
        expect(requests.filter((name) => name === 'Dashboards')).toHaveLength(2);
        await waitFor(() => expect(oldClient.extract()).toEqual({}));
        expect(container.textContent).not.toContain('A dashboard');
    } finally {
        act(() => {
            root.unmount();
        });
        container.remove();
    }
});
