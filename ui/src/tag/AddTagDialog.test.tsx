import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {AddTagDialog} from './AddTagDialog';
import {TAG_COLOR_PALETTE} from './color';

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

it('creates the tag with the span profile override and refetches with it', async () => {
    const requests: Array<{name: string; headers: Record<string, string>}> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                requests.push({
                    name: operation.operationName,
                    headers: (operation.getContext().headers || {}) as Record<string, string>,
                });
                if (operation.operationName === 'AddTag') {
                    const variables = operation.variables as {name: string; color: string; description?: string};
                    observer.next({
                        data: {
                            createTag: {
                                __typename: 'TagDefinition',
                                key: variables.name,
                                color: variables.color,
                                description: variables.description || '',
                                profileId: 7,
                            },
                        },
                    });
                } else if (operation.operationName === 'Tags') {
                    observer.next({data: {tags: []}});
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
    try {
        act(() => {
            root.render(
                <StyledEngineProvider injectFirst>
                    <ThemeProvider theme={createTheme()}>
                        <ApolloProvider client={client}>
                            <SnackbarProvider>
                                <AddTagDialog open={true} initialName="" close={() => undefined} profileId={7} />
                            </SnackbarProvider>
                        </ApolloProvider>
                    </ThemeProvider>
                </StyledEngineProvider>
            );
        });
        const input = document.querySelector<HTMLInputElement>('#name');
        if (!input) {
            throw new Error('name input not found');
        }
        await act(async () => {
            setInputValue(input, 'newtag');
        });
        const createButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (button) => button.textContent?.trim() === 'Create Tag'
        );
        if (!createButton) {
            throw new Error('Create Tag button not found');
        }
        const cancelButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (button) => button.textContent?.trim() === 'Cancel'
        );
        expect(createButton.classList.contains('MuiButton-contained')).toBe(true);
        expect(cancelButton?.classList.contains('MuiButton-outlined')).toBe(true);
        await act(async () => {
            createButton.click();
        });
        await waitFor(() => expect(requests.filter((r) => r.name === 'AddTag')).toHaveLength(1));
        await waitFor(() => expect(requests.some((r) => r.name === 'Tags')).toBe(true));
        for (const request of requests.filter((r) => r.name === 'AddTag' || r.name === 'Tags')) {
            expect(request.headers['X-Traggo-Profile']).toBe('7');
        }
    } finally {
        act(() => root.unmount());
        container.remove();
    }
});

const mountDialog = () => {
    const requests: Array<{name: string; variables: Record<string, unknown>}> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                requests.push({
                    name: operation.operationName,
                    variables: (operation.variables || {}) as Record<string, unknown>,
                });
                if (operation.operationName === 'AddTag') {
                    const variables = operation.variables as {name: string; color: string; description?: string};
                    observer.next({
                        data: {
                            createTag: {
                                __typename: 'TagDefinition',
                                key: variables.name,
                                color: variables.color,
                                description: variables.description || '',
                                profileId: 1,
                            },
                        },
                    });
                } else if (operation.operationName === 'Tags') {
                    observer.next({data: {tags: []}});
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
                            <AddTagDialog open={true} initialName="" close={() => undefined} />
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
    const button = (label: string) => {
        const found = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (b) => b.textContent?.trim() === label
        );
        if (!found) {
            throw new Error(`${label} button not found`);
        }
        return found;
    };
    const hexInput = () => {
        const input = document.querySelector<HTMLInputElement>('input[aria-label="Hex color"]');
        if (!input) {
            throw new Error('hex input not found');
        }
        return input;
    };
    return {container, requests, button, hexInput, unmount};
};

it('creates the tag with the typed and normalized hex color', async () => {
    const {requests, button, hexInput, unmount} = mountDialog();
    try {
        const name = document.querySelector<HTMLInputElement>('#name');
        if (!name) {
            throw new Error('name input not found');
        }
        await act(async () => {
            setInputValue(name, 'newtag');
        });
        await act(async () => {
            setInputValue(hexInput(), '#1A2B3C');
        });
        await act(async () => {
            button('Create Tag').click();
        });
        await waitFor(() => expect(requests.filter((r) => r.name === 'AddTag')).toHaveLength(1));
        expect(requests.find((r) => r.name === 'AddTag')?.variables.color).toBe('#1a2b3c');
    } finally {
        unmount();
    }
});

afterEach(() => {
    vi.restoreAllMocks();
});

it('preselects a random palette color and sends it when untouched', async () => {
    vi.spyOn(Math, 'random').mockReturnValue(0.5);
    const {requests, button, hexInput, unmount} = mountDialog();
    try {
        expect(hexInput().value.toLowerCase()).toBe(TAG_COLOR_PALETTE[8]);
        const name = document.querySelector<HTMLInputElement>('#name');
        if (!name) {
            throw new Error('name input not found');
        }
        await act(async () => {
            setInputValue(name, 'newtag');
        });
        await act(async () => {
            button('Create Tag').click();
        });
        await waitFor(() => expect(requests.filter((r) => r.name === 'AddTag')).toHaveLength(1));
        expect(requests.find((r) => r.name === 'AddTag')?.variables.color).toBe(TAG_COLOR_PALETTE[8]);
    } finally {
        unmount();
    }
});

it('preselects a different color on each open', () => {
    const random = vi.spyOn(Math, 'random').mockReturnValue(0);
    const first = mountDialog();
    let firstColor: string;
    try {
        firstColor = first.hexInput().value.toLowerCase();
    } finally {
        first.unmount();
    }
    random.mockReturnValue(0.99);
    const second = mountDialog();
    try {
        const secondColor = second.hexInput().value.toLowerCase();
        expect(secondColor).not.toBe(firstColor);
        expect(TAG_COLOR_PALETTE).toContain(firstColor);
        expect(TAG_COLOR_PALETTE).toContain(secondColor);
    } finally {
        second.unmount();
    }
});

it('blocks creating a tag with an invalid hex color', async () => {
    const {requests, button, hexInput, unmount} = mountDialog();
    try {
        await act(async () => {
            setInputValue(hexInput(), 'red');
        });
        expect(document.body.textContent).toContain('Use a hex color like #1a2b3c');
        expect(button('Create Tag').disabled).toBe(true);
        await act(async () => {
            button('Create Tag').click();
        });
        await flush();
        expect(requests.filter((r) => r.name === 'AddTag')).toHaveLength(0);
    } finally {
        unmount();
    }
});

it('creates a global tag when the Global switch is on', async () => {
    const variables: Array<Record<string, unknown>> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'AddTag') {
                    variables.push(operation.variables as Record<string, unknown>);
                    const vars = operation.variables as {name: string; color: string; description?: string};
                    observer.next({
                        data: {
                            createTag: {
                                __typename: 'TagDefinition',
                                key: vars.name,
                                color: vars.color,
                                description: vars.description || '',
                                profileId: null,
                                global: true,
                                globalColor: vars.color,
                                hidden: false,
                                overrides: [],
                            },
                        },
                    });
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
    try {
        act(() => {
            root.render(
                <StyledEngineProvider injectFirst>
                    <ThemeProvider theme={createTheme()}>
                        <ApolloProvider client={client}>
                            <SnackbarProvider>
                                <AddTagDialog open={true} initialName="shared" close={() => undefined} />
                            </SnackbarProvider>
                        </ApolloProvider>
                    </ThemeProvider>
                </StyledEngineProvider>
            );
        });
        const globalSwitch = document.querySelector<HTMLInputElement>('input[aria-label="Global (all profiles)"]');
        if (!globalSwitch) {
            throw new Error('global switch not found');
        }
        await act(async () => {
            globalSwitch.click();
        });
        const createButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (button) => button.textContent?.trim() === 'Create Tag'
        );
        if (!createButton) {
            throw new Error('Create Tag button not found');
        }
        await act(async () => {
            createButton.click();
        });
        await waitFor(() => expect(variables).toHaveLength(1));
        expect(variables[0].global).toBe(true);
    } finally {
        act(() => root.unmount());
        container.remove();
    }
});
