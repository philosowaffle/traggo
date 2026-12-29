import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {QuickAddSettingsPage} from './QuickAddSettingsPage';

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

const setInputValue = (input: HTMLInputElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native input value setter');
    }
    setter.call(input, value);
    input.dispatchEvent(new Event('input', {bubbles: true}));
};

type MockTag = {key: string; value: string};
type MockSet = {id: number; name: string; tags: MockTag[]};

const mount = (options: {sets?: MockSet[]; tags?: string[]}) => {
    const store = (options.sets || []).map((set) => ({...set, tags: set.tags.map((tag) => ({...tag}))}));
    const tagKeys = options.tags || ['project', 'client'];
    const created: Array<{name: string; tags: MockTag[]}> = [];
    const updated: Array<{id: number; name: string; tags: MockTag[]}> = [];
    const removed: number[] = [];
    let nextId = 100;

    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                const variables = operation.variables as Record<string, unknown>;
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
                            quickAddTagSets: store.map((set) => ({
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
                if (operation.operationName === 'CreateQuickAddTagSet') {
                    const name = variables.name as string;
                    const tags = variables.tags as MockTag[];
                    created.push({name, tags});
                    const saved = {id: nextId++, name, tags};
                    store.push(saved);
                    observer.next({
                        data: {
                            createQuickAddTagSet: {
                                __typename: 'QuickAddTagSet',
                                profileId: 1,
                                id: saved.id,
                                name: saved.name,
                                tags: saved.tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
                            },
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'UpdateQuickAddTagSet') {
                    const id = variables.id as number;
                    const name = variables.name as string;
                    const tags = variables.tags as MockTag[];
                    updated.push({id, name, tags});
                    const existing = store.find((set) => set.id === id);
                    if (existing) {
                        existing.name = name;
                        existing.tags = tags;
                    }
                    observer.next({
                        data: {
                            updateQuickAddTagSet: {
                                __typename: 'QuickAddTagSet',
                                id,
                                name,
                                tags: tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
                            },
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'RemoveQuickAddTagSet') {
                    const id = variables.id as number;
                    removed.push(id);
                    const index = store.findIndex((set) => set.id === id);
                    const existing = index >= 0 ? store.splice(index, 1)[0] : {id, name: '', tags: []};
                    observer.next({
                        data: {
                            removeQuickAddTagSet: {
                                __typename: 'QuickAddTagSet',
                                profileId: 1,
                                id: existing.id,
                                name: existing.name,
                                tags: existing.tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
                            },
                        },
                    });
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'SuggestTagValue') {
                    observer.next({data: {values: []}});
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
                            <QuickAddSettingsPage />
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
    return {container, created, updated, removed, unmount};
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

it('lists items and flags stale ones with their missing keys', async () => {
    const {container, unmount} = mount({
        sets: [
            {id: 1, name: 'Valid item', tags: [{key: 'project', value: 'traggo'}]},
            {
                id: 2,
                name: 'Stale item',
                tags: [
                    {key: 'gone', value: 'x'},
                    {key: 'client', value: 'acme'},
                ],
            },
        ],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Valid item'));
        expect(container.textContent).toContain('Stale item');
        expect(container.textContent).toContain('project:traggo');
        expect(container.textContent).toContain('Hidden from Daily: unknown tag(s) gone');
    } finally {
        unmount();
    }
});

it('shows the empty state when there are no items', async () => {
    const {container, unmount} = mount({sets: []});
    try {
        await waitFor(() => expect(container.textContent).toContain('No custom quick-add items yet.'));
    } finally {
        unmount();
    }
});

it('creates an item with a friendly name and tags', async () => {
    const {container, created, unmount} = mount({sets: []});
    try {
        await waitFor(() => expect(container.textContent).toContain('No custom quick-add items yet.'));
        await act(async () => {
            buttonByText(container, 'Create quick-add item').click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('Create quick-add item'));
        expect(buttonByText(dialog(), 'Create').classList.contains('MuiButton-contained')).toBe(true);
        expect(buttonByText(dialog(), 'Cancel').classList.contains('MuiButton-outlined')).toBe(true);
        const nameInput = dialog().querySelector<HTMLInputElement>('#name');
        if (!nameInput) {
            throw new Error('name input not found');
        }
        await act(async () => {
            setInputValue(nameInput, 'Morning');
        });
        const tagInput = dialog().querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!tagInput) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            tagInput.focus();
        });
        await act(async () => {
            setInputValue(tagInput, 'proj');
        });
        await flush();
        const list = document.body.querySelector<HTMLElement>('[data-testid="tag-suggestions"]');
        expect(list).not.toBeNull();
        expect(list?.closest('.MuiDialogContent-root')).toBeNull();
        expect(list?.closest('[role="dialog"]')).toBeNull();
        await act(async () => {
            setInputValue(tagInput, 'project:traggo ');
        });
        await flush();
        await act(async () => {
            buttonByText(dialog(), 'Create').click();
        });
        await waitFor(() => expect(created).toHaveLength(1));
        expect(created[0]).toEqual({name: 'Morning', tags: [{key: 'project', value: 'traggo'}]});
    } finally {
        unmount();
    }
});

it('edits an item and drops stale tags on save', async () => {
    const {container, updated, unmount} = mount({
        sets: [
            {
                id: 2,
                name: 'Stale item',
                tags: [
                    {key: 'gone', value: 'x'},
                    {key: 'client', value: 'acme'},
                ],
            },
        ],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Stale item'));
        const editButton = container.querySelector<HTMLElement>('[title="Edit"]');
        if (!editButton) {
            throw new Error('edit button not found');
        }
        await act(async () => {
            editButton.click();
        });
        await waitFor(() =>
            expect(dialog().textContent).toContain('Removed tags no longer exist and will be dropped on save: gone:x')
        );
        const nameInput = dialog().querySelector<HTMLInputElement>('#name');
        if (!nameInput) {
            throw new Error('name input not found');
        }
        await act(async () => {
            setInputValue(nameInput, 'Fixed item');
        });
        await act(async () => {
            buttonByText(dialog(), 'Save').click();
        });
        await waitFor(() => expect(updated).toHaveLength(1));
        expect(updated[0]).toEqual({id: 2, name: 'Fixed item', tags: [{key: 'client', value: 'acme'}]});
    } finally {
        unmount();
    }
});

it('deletes an item after confirmation', async () => {
    const {container, removed, unmount} = mount({
        sets: [{id: 5, name: 'Delete me', tags: [{key: 'project', value: 'traggo'}]}],
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('Delete me'));
        const deleteButton = container.querySelector<HTMLElement>('[title="Delete"]');
        if (!deleteButton) {
            throw new Error('delete button not found');
        }
        await act(async () => {
            deleteButton.click();
        });
        await waitFor(() => expect(dialog().textContent).toContain("Delete quick-add item 'Delete me'?"));
        expect(buttonByText(dialog(), 'Yes').classList.contains('MuiButton-containedError')).toBe(true);
        expect(buttonByText(dialog(), 'No').classList.contains('MuiButton-outlined')).toBe(true);
        await act(async () => {
            buttonByText(dialog(), 'Yes').click();
        });
        await waitFor(() => expect(removed).toEqual([5]));
    } finally {
        unmount();
    }
});
