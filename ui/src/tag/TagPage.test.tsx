import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {TagPage} from './TagPage';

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

const mount = (description: string) => {
    const updates: UpdateTagVariables[] = [];
    const tag = {__typename: 'TagDefinition', key: 'project', color: '#fff', description, usages: 0};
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
                            <TagPage />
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
