import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, NormalizedCacheObject, Observable, gql, useQuery} from '@apollo/client';
import type {GraphQLFormattedError} from 'graphql';
import moment from 'moment';
import {MemoryRouter} from 'react-router';
import {ApolloProvider, createApolloClient, useResetSession, useSessionExpired} from './ApolloProvider';
import {isUnauthenticated, shouldResetSession} from './session';
import {Dashboards} from '../gql/dashboard';
import {useSettings} from '../gql/settings';
import {Router} from '../Router';
import {BootUserSettings} from './UserSettingsProvider';
import {ThemeProvider} from './ThemeProvider';
import {SnackbarProvider} from './SnackbarProvider';
import {LocalizationProvider} from '@mui/x-date-pickers';
import {AdapterMoment} from '@mui/x-date-pickers/AdapterMoment';
import {CalendarEntryColor, DateLocale, DateTimeInputStyle, DurationFormat, Theme, WeekDay} from '../gql/__generated__';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

class IntersectionObserverStub {
    public observe() {}
    public unobserve() {}
    public disconnect() {}
}

Object.assign(globalThis, {IntersectionObserver: IntersectionObserverStub});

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

describe('isUnauthenticated', () => {
    const error = (message: string, code?: string): GraphQLFormattedError => ({
        message,
        extensions: code ? {code} : {},
    });

    it.each([
        {name: 'error code', errors: [error('anything', 'UNAUTHENTICATED')], expected: true},
        {name: 'legacy message', errors: [error('you need to login')], expected: true},
        {name: 'both', errors: [error('you need to login', 'UNAUTHENTICATED')], expected: true},
        {name: 'permission denied', errors: [error('permission denied')], expected: false},
        {name: 'login failure', errors: [error('Login failed: wrong password')], expected: false},
        {name: 'undefined', errors: undefined, expected: false},
        {name: 'empty list', errors: [], expected: false},
    ])('$name -> $expected', ({errors, expected}) => {
        expect(isUnauthenticated(errors)).toBe(expected);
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
        profileId: 1,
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

type TestUser = {id: number; name: string; admin: boolean; lastProfileId?: number | null};

type TestState = {
    user: TestUser | null;
    loginUser: TestUser;
    savedLocale: DateLocale;
    requests: string[];
};

const makeState = (user: TestUser | null = {id: 1, name: 'A', admin: false, lastProfileId: null}): TestState => ({
    user,
    loginUser: {id: 1, name: 'A', admin: false, lastProfileId: null},
    savedLocale: DateLocale.German,
    requests: [],
});

const FailOne = gql`
    query FailOne {
        dashboards {
            id
        }
    }
`;

const FailTwo = gql`
    query FailTwo {
        devices {
            id
        }
    }
`;

const settingsFor = (locale: DateLocale) => ({
    userSettings: {
        __typename: 'UserSettings',
        theme: Theme.GruvboxDark,
        dateLocale: locale,
        firstDayOfTheWeek: WeekDay.Monday,
        dateTimeInputStyle: DateTimeInputStyle.Fancy,
        durationFormat: DurationFormat.Days,
        calendarEntryColor: CalendarEntryColor.Generated,
    },
});

const createStubLink = (state: TestState) =>
    new ApolloLink((operation) => {
        state.requests.push(operation.operationName);
        return new Observable((observer) => {
            const respond = <T extends Record<string, unknown>>(data: T) => {
                observer.next({data});
                observer.complete();
            };
            const failUnauthenticated = () => {
                state.user = null;
                observer.next({errors: [{message: 'you need to login', extensions: {code: 'UNAUTHENTICATED'}}]});
                observer.complete();
            };
            switch (operation.operationName) {
                case 'CurrentUser':
                    respond({user: state.user ? {__typename: 'User', ...state.user} : null});
                    return;
                case 'Profiles':
                    respond({profiles: [{__typename: 'Profile', id: 1, name: 'Default', timeSpanCount: 0}]});
                    return;
                case 'Login':
                    state.user = state.loginUser;
                    respond({login: {__typename: 'Login', user: {__typename: 'User', ...state.loginUser}}});
                    return;
                case 'Settings':
                    respond(settingsFor(state.user ? state.savedLocale : DateLocale.American));
                    return;
                case 'Version':
                    respond({
                        version: {__typename: 'Version', name: 'test', commit: 'abcdef12', buildDate: '2026-01-01T00:00:00Z'},
                    });
                    return;
                case 'Dashboards':
                    respond({dashboards: []});
                    return;
                case 'Trackers':
                    respond({timers: []});
                    return;
                case 'Tags':
                    respond({tags: []});
                    return;
                case 'TimeSpans':
                    respond({
                        timeSpans: {
                            __typename: 'PagedTimeSpans',
                            timeSpans: [],
                            cursor: {__typename: 'Cursor', startId: 0, offset: 0, pageSize: 30},
                        },
                    });
                    return;
                case 'FailOne':
                case 'FailTwo':
                    failUnauthenticated();
                    return;
                default:
                    observer.next({data: {}});
                    observer.complete();
                    return;
            }
        });
    });

const ExpiredProbe = () => {
    const {expired} = useSessionExpired();
    return <div data-testid="expired">{String(expired)}</div>;
};

const SettingsLocaleProbe = () => {
    const {done, dateLocale} = useSettings();
    return <div data-testid="locale">{done ? dateLocale : 'loading'}</div>;
};

const mountSessionApp = (initialRoute: string, state: TestState) => {
    const link = createStubLink(state);
    const clients: ApolloClient<NormalizedCacheObject>[] = [];
    const createClient = (onUnauthenticated: () => void) => {
        const client = createApolloClient(link, onUnauthenticated);
        clients.push(client);
        return client;
    };
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(
            <ApolloProvider createClient={createClient}>
                <BootUserSettings>
                    <ThemeProvider>
                        <LocalizationProvider dateAdapter={AdapterMoment}>
                            <SnackbarProvider>
                                <ExpiredProbe />
                                <SettingsLocaleProbe />
                                <MemoryRouter initialEntries={[initialRoute]}>
                                    <Router />
                                </MemoryRouter>
                            </SnackbarProvider>
                        </LocalizationProvider>
                    </ThemeProvider>
                </BootUserSettings>
            </ApolloProvider>
        );
    });
    const unmount = () => {
        act(() => {
            root.unmount();
        });
        container.remove();
    };
    return {container, clients, state, unmount};
};

it('TestExpiredSession_ResetsOnceAndShowsNotice', async () => {
    const state = makeState();
    const {container, clients, unmount} = mountSessionApp('/user/settings', state);
    try {
        await waitFor(() => expect(container.textContent).toContain('Date Locale'));
        expect(clients).toHaveLength(1);
        const oldClient = clients[0];
        expect(oldClient.extract()).not.toEqual({});

        await act(async () => {
            await Promise.allSettled([
                oldClient.query({query: FailOne, fetchPolicy: 'network-only'}),
                oldClient.query({query: FailTwo, fetchPolicy: 'network-only'}),
            ]);
        });

        await waitFor(() => expect(container.textContent).toContain('Your session has expired. Please log in again.'));
        expect(clients).toHaveLength(2);
        expect(clients[1]).not.toBe(oldClient);
        await waitFor(() => expect(oldClient.extract()).toEqual({}));
        expect(container.querySelector('[data-testid="expired"]')?.textContent).toBe('true');
        expect(container.textContent).not.toContain('Date Locale');
    } finally {
        unmount();
    }
});

const setInputValue = (input: HTMLInputElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native input value setter');
    }
    setter.call(input, value);
    input.dispatchEvent(new Event('input', {bubbles: true}));
    input.dispatchEvent(new Event('change', {bubbles: true}));
};

it('TestExpiredSession_ReloginRefetchesSettings', async () => {
    const state = makeState();
    const {container, clients, unmount} = mountSessionApp('/user/settings', state);
    try {
        await waitFor(() => expect(container.textContent).toContain('Date Locale'));
        const oldClient = clients[0];
        await act(async () => {
            await Promise.allSettled([oldClient.query({query: FailOne, fetchPolicy: 'network-only'})]);
        });
        await waitFor(() => expect(container.textContent).toContain('Your session has expired. Please log in again.'));
        expect(clients).toHaveLength(2);

        const inputs = container.querySelectorAll<HTMLInputElement>('input');
        expect(inputs.length).toBeGreaterThanOrEqual(2);
        await act(async () => {
            setInputValue(inputs[0], 'A');
            setInputValue(inputs[1], 'secret');
        });

        const settingsBeforeLogin = state.requests.filter((name) => name === 'Settings').length;
        const form = container.querySelector('form');
        expect(form).not.toBeNull();
        await act(async () => {
            form?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });

        await waitFor(() => {
            expect(state.requests.filter((name) => name === 'Settings').length).toBeGreaterThan(settingsBeforeLogin);
            expect(container.querySelector('[data-testid="locale"]')?.textContent).toBe('German');
            expect(container.querySelector('[data-testid="expired"]')?.textContent).toBe('false');
        });
        expect(clients).toHaveLength(2);
        await waitFor(() => expect(moment.locale()).toBe('de'));
        expect(container.textContent).not.toContain('Your session has expired.');
    } finally {
        moment.locale('en');
        unmount();
    }
});

it('TestAnonymousUnauthenticated_NoResetAndNoNotice', async () => {
    const state = makeState(null);
    const {container, clients, unmount} = mountSessionApp('/user/login', state);
    try {
        await waitFor(() => expect(container.textContent).toContain('traggo'));
        expect(clients).toHaveLength(1);
        expect(container.querySelector('[data-testid="expired"]')?.textContent).toBe('false');

        await act(async () => {
            await clients[0].query({query: FailOne, fetchPolicy: 'network-only'}).catch(() => undefined);
        });
        await flush();

        expect(clients).toHaveLength(1);
        expect(container.textContent).not.toContain('Your session has expired');
        expect(container.querySelector('[data-testid="expired"]')?.textContent).toBe('false');
    } finally {
        unmount();
    }
});
