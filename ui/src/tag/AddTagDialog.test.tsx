import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {AddTagDialog} from './AddTagDialog';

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
