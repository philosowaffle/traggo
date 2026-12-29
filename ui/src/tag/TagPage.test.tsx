import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {TagPage} from './TagPage';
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

const setTextareaValue = (textarea: HTMLTextAreaElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native textarea value setter');
    }
    setter.call(textarea, value);
    textarea.dispatchEvent(new Event('input', {bubbles: true}));
};

type UpdateTagVariables = {
    key: string;
    newKey?: string;
    color: string;
    description?: string;
};

const mount = (description: string, allMode = false, color = '#fff') => {
    const updates: UpdateTagVariables[] = [];
    const tag = {
        __typename: 'TagDefinition',
        key: 'project',
        color,
        description,
        usages: 0,
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    };
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'Tags') {
                    observer.next({data: {tags: [tag]}});
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'Dashboards') {
                    observer.next({data: {dashboards: []}});
                    observer.complete();
                    return;
                }
                if (operation.operationName === 'UpdateTag') {
                    const variables = operation.variables as UpdateTagVariables;
                    updates.push(variables);
                    observer.next({
                        data: {
                            updateTag: {
                                __typename: 'TagDefinition',
                                key: variables.newKey || variables.key,
                                color: variables.color,
                                description: variables.description || '',
                                profileId: 1,
                                global: false,
                                globalColor: null,
                                hidden: false,
                                overrides: [],
                            },
                        },
                    });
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
                                    active: allMode ? 'all' : 1,
                                    profiles: [{id: 1, name: 'Default', timeSpanCount: 0}],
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
        act(() => {
            root.unmount();
        });
        container.remove();
    };
    return {container, updates, unmount};
};

const editButton = (container: HTMLElement): HTMLElement => {
    const button = container.querySelector<HTMLElement>('[title="Edit"]');
    if (!button) {
        throw new Error('edit button not found');
    }
    return button;
};

const saveButton = (container: HTMLElement): HTMLElement => {
    const button = container.querySelector<HTMLElement>('[title="Save"]');
    if (!button) {
        throw new Error('save button not found');
    }
    return button;
};

it('shows and saves an updated description', async () => {
    const {container, updates, unmount} = mount('Old description');
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        await act(async () => {
            editButton(container).click();
        });
        await flush();
        const textarea = container.querySelector<HTMLTextAreaElement>('textarea');
        if (!textarea) {
            throw new Error('description field not found');
        }
        expect(textarea.value).toBe('Old description');
        await act(async () => {
            setTextareaValue(textarea, 'Updated description');
        });
        await act(async () => {
            saveButton(container).click();
        });
        await waitFor(() => expect(updates).toHaveLength(1));
        expect(updates[0]).toEqual({
            key: 'project',
            newKey: 'project',
            color: '#fff',
            description: 'Updated description',
        });
    } finally {
        unmount();
    }
});

it('saves an empty string when the description is cleared', async () => {
    const {container, updates, unmount} = mount('Old description');
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        await act(async () => {
            editButton(container).click();
        });
        await flush();
        const textarea = container.querySelector<HTMLTextAreaElement>('textarea');
        if (!textarea) {
            throw new Error('description field not found');
        }
        await act(async () => {
            setTextareaValue(textarea, '');
        });
        await act(async () => {
            saveButton(container).click();
        });
        await waitFor(() => expect(updates).toHaveLength(1));
        expect(updates[0].description).toBe('');
    } finally {
        unmount();
    }
});

it('shows profile tags without profile-only actions in the All profiles view', async () => {
    const {container, unmount} = mount('Old description', true);
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        expect(container.querySelector('[title="Edit"]')).toBeNull();
        expect(container.querySelector('[title="Delete"]')).toBeNull();
        expect(container.querySelector('[title="Make global"]')).toBeNull();
    } finally {
        unmount();
    }
});

it('forces the Global switch when creating a tag in the All profiles view', async () => {
    const {container, unmount} = mount('Old description', true);
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        const createButton = Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
            (button) => button.textContent?.trim() === 'Create Tag'
        );
        if (!createButton) {
            throw new Error('Create Tag button not found');
        }
        await act(async () => {
            createButton.click();
        });
        await waitFor(() =>
            expect(document.body.querySelector<HTMLInputElement>('input[aria-label="Global (all profiles)"]')).not.toBeNull()
        );
        const globalSwitch = document.body.querySelector<HTMLInputElement>('input[aria-label="Global (all profiles)"]')!;
        expect(globalSwitch.checked).toBe(true);
        expect(globalSwitch.disabled).toBe(true);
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
};

const colorInput = (container: HTMLElement): HTMLInputElement => {
    const input = container.querySelector<HTMLInputElement>('input[aria-label="Hex color"]');
    if (!input) {
        throw new Error('hex input not found');
    }
    return input;
};

it('blocks saving an invalid hex color and stays in edit mode', async () => {
    const {container, updates, unmount} = mount('Old description');
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        await act(async () => {
            editButton(container).click();
        });
        await flush();
        await act(async () => {
            setInputValue(colorInput(container), '#zzzzzz');
        });
        expect(container.textContent).toContain('Use a hex color like #1a2b3c');
        expect((saveButton(container) as HTMLButtonElement).disabled).toBe(true);
        await act(async () => {
            saveButton(container).click();
        });
        await flush();
        expect(updates).toHaveLength(0);
        expect(container.querySelector('input[aria-label="Hex color"]')).not.toBeNull();
    } finally {
        unmount();
    }
});

it('saves a normalized hex color', async () => {
    const {container, updates, unmount} = mount('Old description');
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        await act(async () => {
            editButton(container).click();
        });
        await flush();
        await act(async () => {
            setInputValue(colorInput(container), '#00FF00');
        });
        await act(async () => {
            saveButton(container).click();
        });
        await waitFor(() => expect(updates).toHaveLength(1));
        expect(updates[0].color).toBe('#00ff00');
    } finally {
        unmount();
    }
});

it('renders a legacy invalid stored color', async () => {
    const {container, unmount} = mount('Old description', false, '#xxx');
    try {
        await waitFor(() => expect(container.textContent).toContain('Old description'));
        expect(container.textContent).toContain('#xxx');
    } finally {
        unmount();
    }
});
