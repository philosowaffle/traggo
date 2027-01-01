import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {AddDeviceDialog} from './AddDeviceDialog';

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

const setSelectValue = (select: HTMLSelectElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native select value setter');
    }
    setter.call(select, value);
    select.dispatchEvent(new Event('change', {bubbles: true}));
};

const mount = (calls: Array<Record<string, unknown>>, token: string) => {
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'CreateDevice') {
                    calls.push(operation.variables as Record<string, unknown>);
                    observer.next({data: {device: {__typename: 'Login', token}}});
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
                            <AddDeviceDialog open={true} close={() => undefined} initialName="" />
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
    return {unmount};
};

const createButton = () => {
    const button = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
        (candidate) => candidate.textContent?.trim() === 'Create API token'
    );
    if (!button) {
        throw new Error('Create API token button not found');
    }
    return button;
};

const nameInput = () => {
    const input = document.querySelector<HTMLInputElement>('#name');
    if (!input) {
        throw new Error('name input not found');
    }
    return input;
};

const expirySelect = () => {
    const select = document.querySelector<HTMLSelectElement>('select[aria-label="Expires"]');
    if (!select) {
        throw new Error('expires select not found');
    }
    return select;
};

it('defaults to 90 days and shows the token once', async () => {
    const calls: Array<Record<string, unknown>> = [];
    const {unmount} = mount(calls, 'tok123');
    try {
        await act(async () => {
            setInputValue(nameInput(), 'sync-script');
        });
        await act(async () => {
            createButton().click();
        });
        await waitFor(() => expect(calls).toHaveLength(1));
        expect(calls[0]).toEqual({
            name: 'sync-script',
            deviceType: 'NoExpiry',
            expiresInDays: 90,
        });
        await waitFor(() => expect(document.body.textContent).toContain('tok123'));
    } finally {
        unmount();
    }
});

it('sends no expiresInDays for Never', async () => {
    const calls: Array<Record<string, unknown>> = [];
    const {unmount} = mount(calls, 'tok456');
    try {
        await act(async () => {
            setInputValue(nameInput(), 'never-script');
        });
        await act(async () => {
            setSelectValue(expirySelect(), 'never');
        });
        await act(async () => {
            createButton().click();
        });
        await waitFor(() => expect(calls).toHaveLength(1));
        expect(calls[0]).toEqual({
            name: 'never-script',
            deviceType: 'NoExpiry',
        });
        expect(calls[0]).not.toHaveProperty('expiresInDays');
    } finally {
        unmount();
    }
});
