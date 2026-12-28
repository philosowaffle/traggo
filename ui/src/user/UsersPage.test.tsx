import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {UsersPage} from './UsersPage';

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

const rowFor = (container: HTMLElement, text: string): HTMLElement => {
    const row = Array.from(container.querySelectorAll<HTMLElement>('tr')).find((tr) => tr.textContent?.includes(text));
    if (!row) {
        throw new Error(`row '${text}' not found`);
    }
    return row;
};

const mount = () => {
    const users = [
        {id: 1, name: 'admin', admin: true},
        {id: 2, name: 'alice', admin: false},
    ];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'Users') {
                    observer.next({data: {users, currentUser: {id: 1}}});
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
                            <UsersPage />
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
    return {container, unmount};
};

afterEach(() => {
    vi.unstubAllGlobals();
});

it('offers merge into on other users but disables it on the signed-in user', async () => {
    vi.stubGlobal(
        'fetch',
        vi.fn(() =>
            Promise.resolve({
                ok: true,
                json: () => Promise.resolve({enabled: false, passwordLogin: true}),
            })
        )
    );
    const {container, unmount} = mount();
    try {
        await waitFor(() => expect(container.textContent).toContain('alice'));
        const currentRow = rowFor(container, 'admin (current)');
        const otherRow = rowFor(container, 'alice');
        expect(currentRow.querySelector<HTMLButtonElement>('[title="Merge into…"]')?.disabled).toBe(true);
        const mergeButton = otherRow.querySelector<HTMLButtonElement>('[title="Merge into…"]');
        expect(mergeButton?.disabled).toBe(false);

        await act(async () => {
            mergeButton!.click();
        });
        await waitFor(() => expect(document.body.querySelector('[role="dialog"]')?.textContent).toContain('Merge user account'));
        const sourceSelect = document.body.querySelector<HTMLSelectElement>('select[aria-label="Source account"]');
        expect(sourceSelect?.value).toBe('2');
        const targetSelect = document.body.querySelector<HTMLSelectElement>('select[aria-label="Target account"]');
        const optionValues = Array.from(targetSelect?.options ?? []).map((o) => o.value);
        expect(optionValues).not.toContain('2');
        expect(optionValues).toContain('1');
    } finally {
        unmount();
    }
});
