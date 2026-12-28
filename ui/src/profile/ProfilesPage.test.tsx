import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {ProfileContext} from '../provider/profile';
import {ProfilesPage} from './ProfilesPage';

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

type MockProfile = {id: number; name: string; timeSpanCount: number};

const mount = (initial: MockProfile[], options?: {active?: number | 'all'}) => {
    let profiles = initial.map((p) => ({...p}));
    let nextId = Math.max(...profiles.map((p) => p.id), 0) + 1;
    const removed: Array<{id: number; deleteTimeSpans: boolean}> = [];
    const moved: Array<{fromId: number; toId: number}> = [];
    const created: Array<{name: string}> = [];
    const updated: Array<{id: number; name: string}> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                const variables = operation.variables as Record<string, unknown>;
                if (operation.operationName === 'Profiles') {
                    observer.next({
                        data: {
                            profiles: profiles.map((p) => ({__typename: 'Profile', ...p})),
                        },
                    });
                } else if (operation.operationName === 'CreateProfile') {
                    const name = variables.name as string;
                    created.push({name});
                    const createdProfile = {id: nextId++, name, timeSpanCount: 0};
                    profiles = [...profiles, createdProfile];
                    observer.next({data: {createProfile: {__typename: 'Profile', ...createdProfile}}});
                } else if (operation.operationName === 'UpdateProfile') {
                    const id = variables.id as number;
                    const name = variables.name as string;
                    updated.push({id, name});
                    const existing = profiles.find((p) => p.id === id);
                    if (existing) {
                        existing.name = name;
                    }
                    observer.next({
                        data: {updateProfile: {__typename: 'Profile', ...(existing || {id, name, timeSpanCount: 0})}},
                    });
                } else if (operation.operationName === 'RemoveProfile') {
                    const id = variables.id as number;
                    removed.push({id, deleteTimeSpans: variables.deleteTimeSpans as boolean});
                    const found = profiles.find((p) => p.id === id) || profiles[0];
                    profiles = profiles.filter((p) => p.id !== id);
                    observer.next({data: {removeProfile: {__typename: 'Profile', ...found}}});
                } else if (operation.operationName === 'MoveProfileTimeSpans') {
                    const fromId = variables.fromId as number;
                    const toId = variables.toId as number;
                    moved.push({fromId, toId});
                    const from = profiles.find((p) => p.id === fromId);
                    const to = profiles.find((p) => p.id === toId);
                    if (from && to) {
                        to.timeSpanCount += from.timeSpanCount;
                        from.timeSpanCount = 0;
                    }
                    observer.next({data: {moveProfileTimeSpans: 5}});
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
    const switchTo = vi.fn();
    const contextValue = {
        active: (options?.active ?? initial.find((p) => p.id !== initial[0].id)?.id ?? initial[0].id) as number | 'all',
        profiles: initial,
        switchTo,
    };
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <SnackbarProvider>
                            <ProfileContext.Provider value={contextValue}>
                                <ProfilesPage />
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
    const setCount = (id: number, count: number) => {
        const found = profiles.find((p) => p.id === id);
        if (found) {
            found.timeSpanCount = count;
        }
    };
    return {container, removed, moved, created, updated, switchTo, setCount, unmount};
};

const setInputValue = (input: HTMLInputElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native input value setter');
    }
    setter.call(input, value);
    input.dispatchEvent(new Event('input', {bubbles: true}));
};

const rowFor = (container: HTMLElement, name: string): HTMLElement => {
    const row = Array.from(container.querySelectorAll<HTMLElement>('tr')).find((tr) => tr.textContent?.includes(name));
    if (!row) {
        throw new Error(`row '${name}' not found`);
    }
    return row;
};

const dialog = (): HTMLElement => {
    const element = document.body.querySelector<HTMLElement>('[role="dialog"]');
    if (!element) {
        throw new Error('dialog not found');
    }
    return element;
};

const buttonByText = (root: ParentNode, text: string): HTMLButtonElement => {
    const button = Array.from(root.querySelectorAll<HTMLButtonElement>('button')).find(
        (element) => element.textContent?.trim() === text
    );
    if (!button) {
        throw new Error(`button '${text}' not found`);
    }
    return button;
};

it('deletes an empty profile with a simple confirmation', async () => {
    const {container, removed, unmount} = mount([
        {id: 1, name: 'Work', timeSpanCount: 0},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Work'));
        await act(async () => {
            rowFor(container, 'Work').querySelector<HTMLElement>('[title="Delete"]')!.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain("Delete profile 'Work'?"));
        expect(dialog().textContent).toContain('tags, dashboards and quick-add items are deleted too');
        expect(buttonByText(dialog(), 'Delete').classList.contains('MuiButton-containedError')).toBe(true);
        expect(buttonByText(dialog(), 'Cancel').classList.contains('MuiButton-outlined')).toBe(true);
        await act(async () => {
            buttonByText(dialog(), 'Delete').click();
        });
        await waitFor(() => expect(removed).toEqual([{id: 1, deleteTimeSpans: true}]));
    } finally {
        unmount();
    }
});

it('deletes a profile and its entries after choosing delete entries', async () => {
    const {container, removed, moved, unmount} = mount([
        {id: 1, name: 'Work', timeSpanCount: 5},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Work'));
        await act(async () => {
            rowFor(container, 'Work').querySelector<HTMLElement>('[title="Delete"]')!.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('This profile has 5 time entries'));
        const deleteRadio = dialog().querySelector<HTMLInputElement>('input[value="delete"]');
        if (!deleteRadio) {
            throw new Error('delete radio not found');
        }
        await act(async () => {
            deleteRadio.click();
        });
        await act(async () => {
            buttonByText(dialog(), 'Delete').click();
        });
        await waitFor(() => expect(removed).toEqual([{id: 1, deleteTimeSpans: true}]));
        expect(moved).toEqual([]);
    } finally {
        unmount();
    }
});

it('moves entries to another profile before deleting', async () => {
    const {container, removed, moved, unmount} = mount([
        {id: 1, name: 'Work', timeSpanCount: 5},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Work'));
        await act(async () => {
            rowFor(container, 'Work').querySelector<HTMLElement>('[title="Delete"]')!.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('Move 5 entries to another profile'));
        await act(async () => {
            buttonByText(dialog(), 'Delete').click();
        });
        await waitFor(() => expect(removed).toEqual([{id: 1, deleteTimeSpans: false}]));
        expect(moved).toEqual([{fromId: 1, toId: 2}]);
    } finally {
        unmount();
    }
});

it('creates and renames a profile inline', async () => {
    const {container, created, updated, unmount} = mount([
        {id: 1, name: 'Work', timeSpanCount: 0},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Work'));
        const newName = container.querySelector<HTMLInputElement>('input[aria-label="New profile name"]');
        if (!newName) {
            throw new Error('new profile input not found');
        }
        await act(async () => {
            setInputValue(newName, 'Side project');
        });
        await act(async () => {
            buttonByText(container, 'Create profile').click();
        });
        await waitFor(() => expect(created).toEqual([{name: 'Side project'}]));
        await waitFor(() => expect(container.textContent).toContain('Side project'));

        await act(async () => {
            rowFor(container, 'Work').querySelector<HTMLElement>('[title="Edit"]')!.click();
        });
        const renameInput = container.querySelector<HTMLInputElement>('input[aria-label="Profile name"]');
        if (!renameInput) {
            throw new Error('rename input not found');
        }
        await act(async () => {
            setInputValue(renameInput, 'Job');
        });
        await act(async () => {
            container.querySelector<HTMLElement>('[title="Save"]')!.click();
        });
        await waitFor(() => expect(updated).toEqual([{id: 1, name: 'Job'}]));
        await waitFor(() => expect(container.textContent).toContain('Job'));
    } finally {
        unmount();
    }
});

it('fetches fresh counts before deciding how to delete a profile', async () => {
    const {container, setCount, removed, unmount} = mount([
        {id: 1, name: 'Temp', timeSpanCount: 0},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Temp'));
        expect(rowFor(container, 'Temp').textContent).toContain('0');
        setCount(1, 3);
        await act(async () => {
            rowFor(container, 'Temp').querySelector<HTMLElement>('[title="Delete"]')!.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('This profile has 3 time entries'));
        expect(dialog().textContent).toContain('Move 3 entries to another profile');
        expect(dialog().textContent).toContain('Delete 3 entries');
        await act(async () => {
            buttonByText(dialog(), 'Delete').click();
        });
        await waitFor(() => expect(removed).toEqual([{id: 1, deleteTimeSpans: false}]));
    } finally {
        unmount();
    }
});

it('switches to another profile after deleting the active profile', async () => {
    const {container, removed, switchTo, unmount} = mount([
        {id: 1, name: 'Work', timeSpanCount: 0},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Personal'));
        await act(async () => {
            rowFor(container, 'Personal').querySelector<HTMLElement>('[title="Delete"]')!.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain("Delete profile 'Personal'?"));
        await act(async () => {
            buttonByText(dialog(), 'Delete').click();
        });
        await waitFor(() => expect(removed).toEqual([{id: 2, deleteTimeSpans: true}]));
        await waitFor(() => expect(switchTo).toHaveBeenCalledWith(1));
    } finally {
        unmount();
    }
});

it('leaves All profiles when deleting down to one profile', async () => {
    const {container, removed, switchTo, unmount} = mount(
        [
            {id: 1, name: 'Work', timeSpanCount: 0},
            {id: 2, name: 'Personal', timeSpanCount: 0},
        ],
        {active: 'all'}
    );
    try {
        await waitFor(() => expect(container.textContent).toContain('Personal'));
        await act(async () => {
            rowFor(container, 'Personal').querySelector<HTMLElement>('[title="Delete"]')!.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain("Delete profile 'Personal'?"));
        await act(async () => {
            buttonByText(dialog(), 'Delete').click();
        });
        await waitFor(() => expect(removed).toEqual([{id: 2, deleteTimeSpans: true}]));
        await waitFor(() => expect(switchTo).toHaveBeenCalledWith(1));
    } finally {
        unmount();
    }
});

it('hides the merge button when password login is disabled', async () => {
    vi.stubGlobal(
        'fetch',
        vi.fn(() =>
            Promise.resolve({
                ok: true,
                json: () => Promise.resolve({enabled: true, passwordLogin: false}),
            })
        )
    );
    const {container, unmount} = mount([{id: 1, name: 'Work', timeSpanCount: 0}]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Work'));
        await waitFor(() => expect(container.textContent).not.toContain('Merge another account'));
    } finally {
        unmount();
        vi.unstubAllGlobals();
    }
});

it('opens the merge dialog from the merge another account button', async () => {
    vi.stubGlobal(
        'fetch',
        vi.fn(() =>
            Promise.resolve({
                ok: true,
                json: () => Promise.resolve({enabled: false, passwordLogin: true}),
            })
        )
    );
    const {container, unmount} = mount([
        {id: 1, name: 'Work', timeSpanCount: 0},
        {id: 2, name: 'Personal', timeSpanCount: 0},
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('Merge another account'));
        await act(async () => {
            buttonByText(container, 'Merge another account').click();
        });
        await waitFor(() => expect(dialog().querySelector('input[aria-label="Source username"]')).not.toBeNull());
    } finally {
        unmount();
        vi.unstubAllGlobals();
    }
});
