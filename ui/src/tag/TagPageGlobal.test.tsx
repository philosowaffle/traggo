import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {TagPage} from './TagPage';
import {ProfileContext, ProfileSelection} from '../provider/profile';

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

type TagFixture = {
    __typename: 'TagDefinition';
    key: string;
    color: string;
    description: string;
    usages: number;
    profileId: number | null;
    global: boolean;
    globalColor: string | null;
    hidden: boolean;
    overrides: Array<{__typename: 'TagProfileOverride'; profileId: number; color: string | null; hidden: boolean}>;
};

const tagFixture = (overrides: Partial<TagFixture>): TagFixture => ({
    __typename: 'TagDefinition',
    key: 'tag',
    color: '#fff',
    description: '',
    usages: 0,
    profileId: 1,
    global: false,
    globalColor: null,
    hidden: false,
    overrides: [],
    ...overrides,
});

const mount = (tags: TagFixture[], active: ProfileSelection = 1) => {
    const calls: Array<{operation: string; variables: Record<string, unknown>}> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                const variables = operation.variables as Record<string, unknown>;
                if (operation.operationName === 'Tags') {
                    observer.next({data: {tags}});
                } else if (operation.operationName === 'Dashboards') {
                    observer.next({data: {dashboards: []}});
                } else if (operation.operationName === 'QuickAddTagSets') {
                    observer.next({data: {quickAddTagSets: []}});
                } else if (operation.operationName === 'MakeTagGlobal') {
                    calls.push({operation: operation.operationName, variables});
                    const dryRun = variables.dryRun as boolean;
                    observer.next({
                        data: {
                            makeTagGlobal: {
                                __typename: 'MakeTagGlobalResult',
                                tag: tagFixture({
                                    key: variables.key as string,
                                    global: true,
                                    profileId: null,
                                    globalColor: '#fff',
                                }),
                                absorbed: dryRun
                                    ? [
                                          {
                                              __typename: 'AbsorbedTag',
                                              profileId: 2,
                                              profileName: 'Work',
                                              colorOverride: '#222',
                                              descriptionDiffered: true,
                                          },
                                      ]
                                    : [],
                            },
                        },
                    });
                } else if (operation.operationName === 'SetTagProfileOverride') {
                    calls.push({operation: operation.operationName, variables});
                    observer.next({
                        data: {
                            setTagProfileOverride: tagFixture({
                                key: variables.key as string,
                                global: true,
                                profileId: null,
                                globalColor: '#111',
                                hidden: Boolean(variables.hidden),
                            }),
                        },
                    });
                } else if (operation.operationName === 'UpdateTag') {
                    calls.push({operation: operation.operationName, variables});
                    observer.next({data: {updateTag: tagFixture({})}});
                } else if (operation.operationName === 'RemoveTag') {
                    calls.push({operation: operation.operationName, variables});
                    observer.next({data: {removeTag: tagFixture({})}});
                } else {
                    observer.next({data: {}});
                }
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
                                    active,
                                    profiles: [
                                        {id: 1, name: 'Default', timeSpanCount: 0},
                                        {id: 2, name: 'Work', timeSpanCount: 0},
                                    ],
                                    switchTo: () => undefined,
                                }}>
                                <TagPage />
                            </ProfileContext.Provider>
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
    return {container, calls, unmount};
};

const buttonByTitle = (container: HTMLElement, title: string): HTMLElement => {
    const button = container.querySelector<HTMLElement>(`[title="${title}"]`);
    if (!button) {
        throw new Error(`button '${title}' not found`);
    }
    return button;
};

it('edits a global tag in two sections and saves a profile override', async () => {
    const {container, calls, unmount} = mount([
        tagFixture({key: 'shared', color: '#111', global: true, profileId: null, globalColor: '#111'}),
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Global'));
        await act(async () => {
            buttonByTitle(container, 'Edit').click();
        });
        await flush();
        expect(container.textContent).toContain('All profiles');
        expect(container.textContent).toContain('This profile');
        const hideSwitch = document.body.querySelector<HTMLInputElement>('input[aria-label="Hide in this profile"]');
        if (!hideSwitch) {
            throw new Error('hide switch not found');
        }
        await act(async () => {
            hideSwitch.click();
        });
        await act(async () => {
            buttonByTitle(container, 'Save profile override').click();
        });
        await waitFor(() => expect(calls.some((c) => c.operation === 'SetTagProfileOverride')).toBe(true));
        const call = calls.find((c) => c.operation === 'SetTagProfileOverride');
        expect(call?.variables).toEqual({key: 'shared', color: null, hidden: true});
    } finally {
        unmount();
    }
});

it('hides the This profile section in the All profiles view', async () => {
    const {container, unmount} = mount(
        [tagFixture({key: 'shared', color: '#111', global: true, profileId: null, globalColor: '#111'})],
        'all'
    );
    try {
        await waitFor(() => expect(container.textContent).toContain('shared'));
        await act(async () => {
            buttonByTitle(container, 'Edit').click();
        });
        await flush();
        expect(container.textContent).toContain('All profiles');
        expect(container.textContent).not.toContain('This profile');
    } finally {
        unmount();
    }
});

it('warns that deleting a global tag affects all profiles', async () => {
    const {container, unmount} = mount([
        tagFixture({key: 'shared', color: '#111', global: true, profileId: null, globalColor: '#111'}),
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('shared'));
        await act(async () => {
            buttonByTitle(container, 'Delete').click();
        });
        await flush();
        expect(document.body.textContent).toContain('all profiles');
        expect(document.body.textContent).toContain('every time entry in every profile');
    } finally {
        unmount();
    }
});

it('previews absorbed profiles before making a tag global', async () => {
    const {container, calls, unmount} = mount([tagFixture({key: 'local', color: '#111'})]);
    try {
        await waitFor(() => expect(container.textContent).toContain('local'));
        await act(async () => {
            buttonByTitle(container, 'Make global').click();
        });
        await waitFor(() => expect(document.body.textContent).toContain('Work'));
        expect(document.body.textContent).toContain('#222');
        expect(document.body.textContent).toContain('description differs');
        expect(calls.find((c) => c.operation === 'MakeTagGlobal')?.variables).toEqual({key: 'local', dryRun: true});
        const yesButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (button) => button.textContent?.trim() === 'Yes'
        );
        if (!yesButton) {
            throw new Error('confirm button not found');
        }
        await act(async () => {
            yesButton.click();
        });
        await waitFor(() =>
            expect(calls.filter((c) => c.operation === 'MakeTagGlobal').some((c) => c.variables.dryRun === false)).toBe(true)
        );
    } finally {
        unmount();
    }
});
