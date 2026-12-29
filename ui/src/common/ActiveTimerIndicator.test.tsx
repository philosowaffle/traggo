import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {MemoryRouter} from 'react-router';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import moment from 'moment';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {ActiveTimerIndicator} from './ActiveTimerIndicator';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

interface TestTimer {
    __typename: 'TimeSpan';
    id: number;
    start: string;
    end: string | null;
    oldStart: string | null;
    note: string;
    profileId: number;
    tags: Array<{__typename: 'TimeSpanTag'; key: string; value: string}>;
}

const makeTimer = (id: number, secondsAgo: number, tags: Array<{key: string; value: string}> = []): TestTimer => ({
    __typename: 'TimeSpan',
    id,
    start: moment().subtract(secondsAgo, 'seconds').format(),
    end: null,
    oldStart: null,
    note: '',
    profileId: 1,
    tags: tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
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

interface MountOptions {
    timers: TestTimer[];
    path?: string;
    failTrackers?: boolean;
    holdStop?: boolean;
}

const mount = ({timers, path = '/dashboards', failTrackers = false, holdStop = false}: MountOptions) => {
    let serverTimers = timers;
    const stopCalls: Array<{id: number; end: string}> = [];
    let trackersCalls = 0;
    let releaseHeldStop: (() => void) | null = null;

    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'Trackers') {
                    trackersCalls++;
                    if (failTrackers) {
                        observer.next({errors: [{message: 'boom'}]});
                    } else {
                        observer.next({data: {timers: serverTimers}});
                    }
                    observer.complete();
                } else if (operation.operationName === 'StopTimer') {
                    const variables = operation.variables as {id: number; end: string};
                    stopCalls.push(variables);
                    const stopped = serverTimers.find((timer) => timer.id === variables.id);
                    serverTimers = serverTimers.filter((timer) => timer.id !== variables.id);
                    const result = {data: {stopTimeSpan: {...stopped, end: variables.end}}};
                    if (holdStop) {
                        releaseHeldStop = () => {
                            observer.next(result);
                            observer.complete();
                        };
                        return;
                    }
                    observer.next(result);
                    observer.complete();
                } else {
                    observer.next({data: {}});
                    observer.complete();
                }
            })
    );
    const client = new ApolloClient({cache: new InMemoryCache(), link});
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <SnackbarProvider>
                            <MemoryRouter initialEntries={[path]}>
                                <ActiveTimerIndicator />
                            </MemoryRouter>
                        </SnackbarProvider>
                    </ApolloProvider>
                </ThemeProvider>
            </StyledEngineProvider>
        );
    });
    const unmount = () => {
        act(() => root.unmount());
        container.remove();
    };
    return {
        container,
        unmount,
        stopCalls,
        getTrackersCalls: () => trackersCalls,
        releaseStop: () => {
            releaseHeldStop?.();
        },
    };
};

afterEach(() => {
    document.title = 'Traggo';
    vi.useRealTimers();
});

it('shows the running timer in the header and tab title on a non-timesheet page', async () => {
    const {container, unmount} = mount({
        timers: [makeTimer(1, 5025, [{key: 'project', value: 'foo'}])],
        path: '/dashboards',
    });
    try {
        await waitFor(() => expect(document.title).toMatch(/^01:23:4\d · project:foo · Traggo$/));
        expect(container.querySelector('[data-testid="active-timer"]')).not.toBeNull();
        expect(container.querySelector('[data-testid="active-timer-elapsed"]')?.textContent).toMatch(/^01:23:4\d$/);
        expect(container.querySelector('[data-testid="active-timer-tags"]')?.textContent).toBe('project:foo');
        expect(container.querySelector('[data-testid="active-timer-more"]')).toBeNull();
    } finally {
        unmount();
    }
});

it('ticks the elapsed time and title once per second', async () => {
    const start = moment().subtract(10, 'seconds').format();
    const {container, unmount} = mount({
        timers: [{...makeTimer(1, 10), start}],
        path: '/dashboards',
    });
    try {
        await waitFor(() => expect(document.title).toMatch(/^00:00:1\d · Traggo$/));
        const before = document.title;
        await act(async () => {
            await new Promise((resolve) => setTimeout(resolve, 1100));
        });
        expect(document.title).not.toBe(before);
        expect(container.querySelector('[data-testid="active-timer-elapsed"]')?.textContent).not.toBe('00:00:00');
    } finally {
        unmount();
    }
});

it.each(['/timesheet/list', '/timesheet/calendar'])('hides the widget but still sets the title on %s', async (path) => {
    const {container, unmount} = mount({timers: [makeTimer(1, 100, [{key: 'project', value: 'foo'}])], path});
    try {
        await waitFor(() => expect(document.title).toMatch(/^00:01:4\d · project:foo · Traggo$/));
        expect(container.querySelector('[data-testid="active-timer"]')).toBeNull();
    } finally {
        unmount();
    }
});

it('shows the widget on the settings page', async () => {
    const {container, unmount} = mount({timers: [makeTimer(1, 100)], path: '/user/settings'});
    try {
        await waitFor(() => expect(container.querySelector('[data-testid="active-timer"]')).not.toBeNull());
    } finally {
        unmount();
    }
});

it('shows the primary timer with +N, stops it, and promotes the next timer', async () => {
    const older = makeTimer(1, 4000, [{key: 'project', value: 'old'}]);
    const newer = makeTimer(2, 500, [{key: 'project', value: 'new'}]);
    const {container, unmount, stopCalls} = mount({timers: [older, newer], path: '/dashboards'});
    try {
        await waitFor(() => expect(document.title).toMatch(/^00:08:2\d · project:new · \+1 · Traggo$/));
        expect(container.querySelector('[data-testid="active-timer-more"]')?.textContent).toBe('+1');
        expect(container.querySelector('[data-testid="active-timer-tags"]')?.textContent).toBe('project:new');

        const stopButton = container.querySelector('[aria-label="Stop timer"]') as HTMLButtonElement;
        act(() => stopButton.click());

        await waitFor(() => expect(stopCalls).toHaveLength(1));
        expect(stopCalls[0].id).toBe(2);
        expect(stopCalls[0].end).toBeTruthy();
        await waitFor(() =>
            expect(container.querySelector('[data-testid="active-timer-tags"]')?.textContent).toBe('project:old')
        );
        expect(container.querySelector('[data-testid="active-timer-more"]')).toBeNull();
        expect(document.title).toMatch(/^01:06:4\d · project:old · Traggo$/);
    } finally {
        unmount();
    }
});

it('restores the default title when the last timer stops', async () => {
    const {container, unmount} = mount({timers: [makeTimer(1, 100)], path: '/dashboards'});
    try {
        await waitFor(() => expect(document.title).toMatch(/^00:01:4\d · Traggo$/));
        const stopButton = container.querySelector('[aria-label="Stop timer"]') as HTMLButtonElement;
        act(() => stopButton.click());
        await waitFor(() => expect(container.querySelector('[data-testid="active-timer"]')).toBeNull());
        expect(document.title).toBe('Traggo');
    } finally {
        unmount();
    }
});

it('disables the stop button while the stop request is pending', async () => {
    const {container, unmount, releaseStop} = mount({timers: [makeTimer(1, 100)], path: '/dashboards', holdStop: true});
    try {
        await waitFor(() => expect(container.querySelector('[aria-label="Stop timer"]')).not.toBeNull());
        const stopButton = container.querySelector('[aria-label="Stop timer"]') as HTMLButtonElement;
        act(() => stopButton.click());
        await waitFor(() => expect(stopButton.disabled).toBe(true));
        act(() => releaseStop());
        await waitFor(() => expect(container.querySelector('[aria-label="Stop timer"]')).toBeNull());
    } finally {
        unmount();
    }
});

it('restores the default title on unmount', async () => {
    const {container, unmount} = mount({timers: [makeTimer(1, 100)], path: '/dashboards'});
    try {
        await waitFor(() => expect(document.title).toMatch(/^00:01:4\d · Traggo$/));
        unmount();
        expect(document.title).toBe('Traggo');
    } finally {
        if (container.isConnected) {
            unmount();
        }
    }
});

it('renders nothing and keeps the default title when Trackers fails', async () => {
    const {container, unmount} = mount({timers: [], path: '/dashboards', failTrackers: true});
    try {
        await waitFor(() => expect(document.title).toBe('Traggo'));
        expect(container.querySelector('[data-testid="active-timer"]')).toBeNull();
    } finally {
        unmount();
    }
});

it('refetches Trackers when the window regains focus', async () => {
    const {container, unmount, getTrackersCalls} = mount({timers: [], path: '/dashboards'});
    try {
        await waitFor(() => expect(getTrackersCalls()).toBeGreaterThanOrEqual(1));
        const before = getTrackersCalls();
        act(() => {
            window.dispatchEvent(new Event('focus'));
        });
        await waitFor(() => expect(getTrackersCalls()).toBeGreaterThan(before));
        expect(container.querySelector('[data-testid="active-timer"]')).toBeNull();
    } finally {
        unmount();
    }
});
