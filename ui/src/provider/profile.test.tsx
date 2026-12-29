import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, NormalizedCacheObject, Observable, gql, useQuery} from '@apollo/client';
import {MemoryRouter, Route, Routes} from 'react-router';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {createApolloClient} from './ApolloProvider';
import {ProfileContext, ProfileProvider, ProfileSelection, useProfile} from './profile';
import {Page} from '../common/Page';
import {getProfileHeader, setProfileHeader} from './profileHeader';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: (query: string) => ({
        matches: query.includes('min-width'),
        media: query,
        onchange: null,
        addListener: () => undefined,
        removeListener: () => undefined,
        addEventListener: () => undefined,
        removeEventListener: () => undefined,
        dispatchEvent: () => false,
    }),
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

const initialSwitch = (p: ProfileSelection): void => {
    if (p === 'all') {
        return;
    }
};

const ChildQuery = gql`
    query ChildTags {
        tags {
            key
        }
    }
`;

afterEach(() => {
    setProfileHeader('');
});

it('ProfileProvider sets the header and calls resetStore on switch', async () => {
    const headers: Array<Record<string, string>> = [];
    const mutations: Array<{name: string; variables: Record<string, unknown>}> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                const h = (operation.getContext().headers || {}) as Record<string, string>;
                headers.push(h);
                if (operation.operationName === 'Profiles') {
                    observer.next({
                        data: {
                            profiles: [
                                {__typename: 'Profile', id: 1, name: 'Work', timeSpanCount: 2},
                                {__typename: 'Profile', id: 2, name: 'Personal', timeSpanCount: 3},
                            ],
                        },
                    });
                } else if (operation.operationName === 'SetLastProfile') {
                    mutations.push({name: operation.operationName, variables: operation.variables as Record<string, unknown>});
                    observer.next({data: {setLastProfile: {__typename: 'Profile', id: 1, name: 'Work', timeSpanCount: 2}}});
                } else if (operation.operationName === 'ChildTags') {
                    observer.next({data: {tags: []}});
                } else {
                    observer.next({data: {}});
                }
                observer.complete();
            })
    );
    const client: ApolloClient<NormalizedCacheObject> = createApolloClient(link);
    let switchTo: (p: ProfileSelection) => void = initialSwitch;
    let current: ProfileSelection = 1;
    const Probe = () => {
        const profile = useProfile();
        switchTo = profile.switchTo;
        current = profile.active;
        useQuery(ChildQuery);
        return <div>{String(profile.active)}</div>;
    };
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    try {
        act(() => {
            root.render(
                <ApolloProvider client={client}>
                    <MemoryRouter initialEntries={['/timesheet/list']}>
                        <ProfileProvider lastProfileId={2}>
                            <Probe />
                        </ProfileProvider>
                    </MemoryRouter>
                </ApolloProvider>
            );
        });
        await waitFor(() => expect(container.textContent).toBe('2'));
        expect(current).toBe(2);
        expect(getProfileHeader()).toBe('2');
        await waitFor(() => expect(headers.some((h) => h['X-Traggo-Profile'] === '2')).toBe(true));
        const before = headers.length;
        const resetStore = vi.spyOn(client, 'resetStore');

        act(() => switchTo(1));
        await waitFor(() => expect(container.textContent).toBe('1'));
        expect(getProfileHeader()).toBe('1');
        await waitFor(() => expect(mutations).toEqual([{name: 'SetLastProfile', variables: {id: 1}}]));
        await waitFor(() => expect(headers.slice(before).some((h) => h['X-Traggo-Profile'] === '1')).toBe(true));
        await waitFor(() =>
            expect(headers.slice(before).filter((h) => h['X-Traggo-Profile'] === '1').length).toBeGreaterThanOrEqual(2)
        );
        expect(resetStore).toHaveBeenCalledTimes(1);
    } finally {
        act(() => root.unmount());
        container.remove();
    }
});

it('header link respects a per-operation override', async () => {
    const sent: Array<Record<string, string>> = [];
    const link = new ApolloLink((operation) => {
        sent.push((operation.getContext().headers || {}) as Record<string, string>);
        return new Observable((observer) => {
            observer.next({data: {tags: []}});
            observer.complete();
        });
    });
    const client = createApolloClient(link);
    setProfileHeader('1');
    await client.query({query: ChildQuery, fetchPolicy: 'network-only'});
    await client.query({
        query: ChildQuery,
        fetchPolicy: 'network-only',
        context: {headers: {'X-Traggo-Profile': '2'}},
    });
    expect(sent[0]['X-Traggo-Profile']).toBe('1');
    expect(sent[1]['X-Traggo-Profile']).toBe('2');
});

const mountPage = (profiles: Array<{id: number; name: string; timeSpanCount: number}>) => {
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'CurrentUser') {
                    observer.next({
                        data: {
                            user: {__typename: 'User', id: 1, name: 'A', admin: false, lastProfileId: null},
                        },
                    });
                } else if (operation.operationName === 'Version') {
                    observer.next({
                        data: {
                            version: {__typename: 'Version', name: 'test', commit: 'abcdef12', buildDate: '2026-01-01T00:00:00Z'},
                        },
                    });
                } else if (operation.operationName === 'Dashboards') {
                    observer.next({data: {dashboards: []}});
                } else if (operation.operationName === 'Trackers') {
                    observer.next({data: {timers: []}});
                } else {
                    observer.next({data: {}});
                }
                observer.complete();
            })
    );
    const client = createApolloClient(link);
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <MemoryRouter initialEntries={['/timesheet/list']}>
                            <ProfileContext.Provider value={{active: profiles[0].id, profiles, switchTo: () => undefined}}>
                                <Routes>
                                    <Route path="/*" element={<Page>ok</Page>} />
                                </Routes>
                            </ProfileContext.Provider>
                        </MemoryRouter>
                    </ApolloProvider>
                </ThemeProvider>
            </StyledEngineProvider>
        );
    });
    const unmount = () => {
        act(() => root.unmount());
        container.remove();
    };
    return {container, unmount};
};

it('ProfileProvider clamps All profiles to the only remaining profile', async () => {
    let serverProfiles = [
        {__typename: 'Profile', id: 1, name: 'Work', timeSpanCount: 1},
        {__typename: 'Profile', id: 2, name: 'Personal', timeSpanCount: 1},
    ];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'Profiles') {
                    observer.next({data: {profiles: serverProfiles}});
                } else if (operation.operationName === 'SetLastProfile') {
                    observer.next({data: {setLastProfile: {__typename: 'Profile', id: 1, name: 'Work', timeSpanCount: 1}}});
                } else {
                    observer.next({data: {}});
                }
                observer.complete();
            })
    );
    const client = createApolloClient(link);
    let switchTo: (p: ProfileSelection) => void = initialSwitch;
    const Probe = () => {
        const profile = useProfile();
        switchTo = profile.switchTo;
        return <div>{String(profile.active)}</div>;
    };
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    try {
        act(() => {
            root.render(
                <ApolloProvider client={client}>
                    <MemoryRouter initialEntries={['/timesheet/list']}>
                        <ProfileProvider>
                            <Probe />
                        </ProfileProvider>
                    </MemoryRouter>
                </ApolloProvider>
            );
        });
        await waitFor(() => expect(container.textContent).toBe('1'));
        act(() => switchTo('all'));
        await waitFor(() => expect(container.textContent).toBe('all'));
        expect(getProfileHeader()).toBe('all');

        serverProfiles = [{__typename: 'Profile', id: 1, name: 'Work', timeSpanCount: 1}];
        await act(async () => {
            await client.refetchQueries({include: ['Profiles']});
        });
        await waitFor(() => expect(container.textContent).toBe('1'));
        expect(getProfileHeader()).toBe('1');
    } finally {
        act(() => root.unmount());
        container.remove();
    }
});

it('Page hides the switcher with one profile and shows it with two', async () => {
    const one = mountPage([{id: 1, name: 'Default', timeSpanCount: 0}]);
    try {
        await waitFor(() => expect(one.container.textContent).toContain('Timesheet'));
        expect(one.container.querySelector('[data-testid="profile-switcher"]')).toBeNull();
    } finally {
        one.unmount();
    }
    const two = mountPage([
        {id: 1, name: 'Work', timeSpanCount: 0},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(two.container.querySelector('[data-testid="profile-switcher"]')).not.toBeNull());
    } finally {
        two.unmount();
    }
});
