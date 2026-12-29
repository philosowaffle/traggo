import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {QuickAdd} from './QuickAdd';
import {ProfileContext} from '../provider/profile';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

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

type MockTag = {key: string; value: string};
type MockSet = {id: number; name: string; tags: MockTag[]};

const mount = (options: {
    sets?: MockSet[];
    tags?: string[];
    spans?: Array<{id: number; start: string; tags: MockTag[]}>;
    allMode?: boolean;
}) => {
    const sets = options.sets || [];
    const tagKeys = options.tags || ['project', 'client'];
    const spans =
        options.spans !== undefined
            ? options.spans
            : [{id: 1, start: '2024-01-01T10:00:00Z', tags: [{key: 'project', value: 'traggo'}]}];
    const started: Array<{start: string; tags: MockTag[]; note: string}> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'RecentTimeSpans') {
                    observer.next({
                        data: {
                            timeSpans: {
                                __typename: 'PagedTimeSpans',
                                timeSpans: spans.map((span) => ({
                                    __typename: 'TimeSpan',
                                    id: span.id,
                                    start: span.start,
                                    end: null,
                                    tags: span.tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
                                    oldStart: null,
                                    note: '',
                                    profileId: 1,
                                })),
                                cursor: {__typename: 'Cursor', startId: 1, offset: 0, pageSize: 100},
                            },
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'Tags') {
                    observer.next({
                        data: {
                            tags: tagKeys.map((key) => ({
                                __typename: 'TagDefinition',
                                key,
                                color: '#fff',
                                description: '',
                                usages: 0,
                                profileId: 1,
                                global: false,
                                globalColor: null,
                                hidden: false,
                                overrides: [],
                            })),
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'QuickAddTagSets') {
                    observer.next({
                        data: {
                            quickAddTagSets: sets.map((set) => ({
                                __typename: 'QuickAddTagSet',
                                profileId: 1,
                                id: set.id,
                                name: set.name,
                                tags: set.tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
                            })),
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'StartTimer') {
                    const variables = operation.variables as {start: string; tags: MockTag[]; note: string};
                    started.push(variables);
                    observer.next({
                        data: {
                            createTimeSpan: {
                                __typename: 'TimeSpan',
                                id: 99,
                                start: variables.start,
                                end: null,
                                tags: variables.tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
                                oldStart: null,
                                note: '',
                                profileId: 1,
                            },
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'Trackers') {
                    observer.next({data: {timers: []}});
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'TimeSpanTotals') {
                    observer.next({data: {timeSpanTotals: []}});
                    observer.complete();
                    return;
                }
                observer.next({data: {}});
                observer.complete();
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
                            <ProfileContext.Provider
                                value={{
                                    active: options.allMode ? 'all' : 1,
                                    profiles: [{id: 1, name: 'Default', timeSpanCount: 0}],
                                    switchTo: () => undefined,
                                }}>
                                <QuickAdd />
                            </ProfileContext.Provider>
                        </SnackbarProvider>
                    </ApolloProvider>
                </ThemeProvider>
            </StyledEngineProvider>
        );
    });
    const unmount = () => {
        act(() => {
            root.unmount();
        });
        container.remove();
    };
    return {container, started, unmount};
};

const findChipByLabel = (container: HTMLElement, label: string): HTMLElement => {
    const chip = Array.from(container.querySelectorAll<HTMLElement>('.MuiChip-root')).find(
        (element) => element.getAttribute('aria-label') === label
    );
    if (!chip) {
        throw new Error(`chip '${label}' not found`);
    }
    return chip;
};

it('renders the auto row unchanged with no custom items', async () => {
    const {container, unmount} = mount({sets: []});
    try {
        await waitFor(() => expect(container.textContent).toContain('Quick start'));
        expect(container.textContent).not.toContain('Custom');
        expect(container.textContent).toContain('project:traggo');
        expect(findChipByLabel(container, 'Start project:traggo').getAttribute('title')).toBe('project:traggo');
    } finally {
        unmount();
    }
});

it('renders both columns with custom items', async () => {
    const {container, unmount} = mount({
        sets: [{id: 7, name: 'My item', tags: [{key: 'project', value: 'traggo'}]}],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Custom'));
        expect(container.textContent).toContain('Quick start');
        expect(findChipByLabel(container, 'Start My item: project:traggo').textContent).toContain('My item');
    } finally {
        unmount();
    }
});

it('renders only the custom column when there are no auto sets', async () => {
    const {container, unmount} = mount({
        spans: [],
        sets: [{id: 7, name: 'My item', tags: [{key: 'project', value: 'traggo'}]}],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Custom'));
        expect(container.textContent).not.toContain('Quick start');
        expect(container.textContent).toContain('My item');
    } finally {
        unmount();
    }
});

it('hides stale custom items', async () => {
    const {container, unmount} = mount({
        spans: [],
        sets: [{id: 7, name: 'Stale item', tags: [{key: 'gone', value: 'x'}]}],
    });
    try {
        await flush();
        await flush();
        expect(container.textContent).not.toContain('Stale item');
        expect(container.textContent).not.toContain('Custom');
    } finally {
        unmount();
    }
});

it('shows the tag list tooltip on keyboard focus', async () => {
    const {container, unmount} = mount({
        sets: [
            {
                id: 7,
                name: 'My item',
                tags: [
                    {key: 'project', value: 'traggo'},
                    {key: 'client', value: 'acme'},
                ],
            },
        ],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Custom'));
        const chip = findChipByLabel(container, 'Start My item: project:traggo client:acme');
        await act(async () => {
            chip.focus();
        });
        await act(async () => {
            await new Promise((resolve) => setTimeout(resolve, 250));
        });
        expect(document.body.textContent).toContain('project:traggo client:acme');
    } finally {
        unmount();
    }
});

it('starts one timer with exactly the custom tags and an empty note on double click', async () => {
    const {container, started, unmount} = mount({
        sets: [
            {
                id: 7,
                name: 'My item',
                tags: [
                    {key: 'client', value: 'acme'},
                    {key: 'project', value: 'traggo'},
                ],
            },
        ],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Custom'));
        const chip = findChipByLabel(container, 'Start My item: client:acme project:traggo');
        await act(async () => {
            chip.click();
            chip.click();
        });
        await waitFor(() => expect(started).toHaveLength(1));
        expect(started[0].tags).toEqual([
            {key: 'client', value: 'acme'},
            {key: 'project', value: 'traggo'},
        ]);
        expect(started[0].note).toBe('');
    } finally {
        unmount();
    }
});

it('renders nothing in the All profiles view', async () => {
    const {container, unmount} = mount({allMode: true});
    try {
        await flush();
        await flush();
        expect(container.textContent).toBe('');
    } finally {
        unmount();
    }
});
