import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {Tracker} from './Tracker';
import {TagSelectorEntry} from '../tag/tagSelectorEntry';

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

type MockTag = {key: string; value: string};

const entry = (key: string, value: string): TagSelectorEntry => ({
    tag: {
        key,
        color: '#fff',
        description: '',
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    },
    value,
});

const mount = (selectedEntries: TagSelectorEntry[]) => {
    const pinCalls: Array<{tags: MockTag[]; global: boolean}> = [];
    const selectionChanges: TagSelectorEntry[][] = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                if (operation.operationName === 'Tags') {
                    observer.next({
                        data: {
                            tags: [
                                {
                                    __typename: 'TagDefinition',
                                    key: 'project',
                                    color: '#fff',
                                    description: '',
                                    usages: 0,
                                    profileId: 1,
                                    global: false,
                                    globalColor: null,
                                    hidden: false,
                                    overrides: [],
                                },
                            ],
                        },
                    });
                } else if (operation.operationName === 'PinQuickStart') {
                    const variables = operation.variables as {tags: MockTag[]; global: boolean};
                    pinCalls.push(variables);
                    observer.next({
                        data: {
                            pinQuickStart: {
                                __typename: 'QuickStartPin',
                                id: 1,
                                global: variables.global,
                                profileId: variables.global ? null : 1,
                                tags: variables.tags.map((tag) => ({__typename: 'TimeSpanTag', ...tag})),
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
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <SnackbarProvider>
                            <Tracker
                                selectedEntries={selectedEntries}
                                onSelectedEntriesChanged={(entries) => selectionChanges.push(entries)}
                            />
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
    return {container, pinCalls, selectionChanges, unmount};
};

const openMenu = async (container: HTMLElement) => {
    const icon = container.querySelector<SVGElement>('svg[data-testid="MoreVertIcon"]');
    const button = icon?.closest('button');
    if (!button) {
        throw new Error('more menu button not found');
    }
    await act(async () => {
        button.click();
    });
    await waitFor(() => expect(document.body.textContent).toContain('Pin to this profile'));
};

const menuItem = (label: string): HTMLElement => {
    const item = Array.from(document.body.querySelectorAll<HTMLElement>('[role="menuitem"]')).find(
        (el) => el.textContent === label
    );
    if (!item) {
        throw new Error(`menu item '${label}' not found`);
    }
    return item;
};

it('disables pin menu actions when no tags are selected', async () => {
    const {container, unmount} = mount([]);
    try {
        await waitFor(() => expect(container.textContent).toContain('start'));
        await openMenu(container);
        expect(menuItem('Pin to this profile').getAttribute('aria-disabled')).toBe('true');
        expect(menuItem('Pin to all profiles').getAttribute('aria-disabled')).toBe('true');
    } finally {
        unmount();
    }
});

it('pins the current selection to the profile and globally without changing selection', async () => {
    const selected = [entry('project', 'traggo')];
    const {container, pinCalls, selectionChanges, unmount} = mount(selected);
    try {
        await waitFor(() => expect(container.textContent).toContain('start'));
        await openMenu(container);
        await act(async () => {
            menuItem('Pin to this profile').click();
        });
        await waitFor(() => expect(pinCalls).toHaveLength(1));
        expect(pinCalls[0]).toEqual({tags: [{key: 'project', value: 'traggo'}], global: false});

        await openMenu(container);
        await act(async () => {
            menuItem('Pin to all profiles').click();
        });
        await waitFor(() => expect(pinCalls).toHaveLength(2));
        expect(pinCalls[1]).toEqual({tags: [{key: 'project', value: 'traggo'}], global: true});
        expect(selectionChanges).toEqual([]);
    } finally {
        unmount();
    }
});
