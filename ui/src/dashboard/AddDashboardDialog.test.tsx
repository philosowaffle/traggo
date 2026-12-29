import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {ProfileContext} from '../provider/profile';
import {AddDashboardDialog} from './AddDashboardDialog';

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

it('creates a chosen-profile global dashboard', async () => {
    const calls: Array<Record<string, unknown>> = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'CreateDashboard') {
                    calls.push(operation.variables as Record<string, unknown>);
                    observer.next({data: {createDashboard: {__typename: 'Dashboard', id: 1}}});
                } else if (operation.operationName === 'Dashboards') {
                    observer.next({data: {dashboards: []}});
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
                                <ProfileContext.Provider
                                    value={{
                                        active: 1,
                                        profiles: [
                                            {id: 1, name: 'Default', timeSpanCount: 0},
                                            {id: 2, name: 'Work', timeSpanCount: 0},
                                        ],
                                        switchTo: () => undefined,
                                    }}>
                                    <AddDashboardDialog open={true} close={() => undefined} />
                                </ProfileContext.Provider>
                            </SnackbarProvider>
                        </ApolloProvider>
                    </ThemeProvider>
                </StyledEngineProvider>
            );
        });
        const nameInput = document.querySelector<HTMLInputElement>('#name');
        if (!nameInput) {
            throw new Error('name input not found');
        }
        await act(async () => {
            setInputValue(nameInput, 'Global dash');
        });
        const scopeSelect = document.querySelector<HTMLSelectElement>('select[aria-label="Dashboard scope"]');
        if (!scopeSelect) {
            throw new Error('scope select not found');
        }
        await act(async () => {
            setSelectValue(scopeSelect, 'CHOSEN_PROFILES');
        });
        const workCheckbox = document.querySelector<HTMLInputElement>('input[aria-label="Scope profile Work"]');
        if (!workCheckbox) {
            throw new Error('work checkbox not found');
        }
        await act(async () => {
            workCheckbox.click();
        });
        const createButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (button) => button.textContent?.trim() === 'Create Dashboard'
        );
        if (!createButton) {
            throw new Error('Create Dashboard button not found');
        }
        await act(async () => {
            createButton.click();
        });
        await waitFor(() => expect(calls).toHaveLength(1));
        expect(calls[0]).toEqual({
            name: 'Global dash',
            scope: {scope: 'CHOSEN_PROFILES', profileIds: [2]},
        });
    } finally {
        act(() => root.unmount());
        container.remove();
    }
});
