import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {TagPage} from './TagPage';
import {ProfileContext, ProfileInfo, ProfileSelection} from '../provider/profile';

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

type TagFixture = {
    __typename: 'TagDefinition';
    key: string;
    color: string;
    description: string;
    usages: number;
    profileId: number | null;
    global: boolean;
    globalColor: string | null;
    hidden: boolean;
    overrides: Array<{__typename: 'TagProfileOverride'; profileId: number; color: string | null; hidden: boolean}>;
};

const tagFixture = (overrides: Partial<TagFixture>): TagFixture => ({
    __typename: 'TagDefinition',
    key: 'tag',
    color: '#fff',
    description: '',
    usages: 0,
    profileId: 1,
    global: false,
    globalColor: null,
    hidden: false,
    overrides: [],
    ...overrides,
});

const defaultProfiles: ProfileInfo[] = [
    {id: 1, name: 'Default', timeSpanCount: 0},
    {id: 2, name: 'Work', timeSpanCount: 0},
];

const mount = (
    tags: TagFixture[],
    options?: {
        active?: ProfileSelection;
        profiles?: ProfileInfo[];
        copyResult?: {copied: string[]; skipped: string[]};
    }
) => {
    const calls: Array<{operation: string; variables: Record<string, unknown>}> = [];
    const profiles = options?.profiles || defaultProfiles;
    const copyResult = options?.copyResult || {copied: [], skipped: []};
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                const variables = operation.variables as Record<string, unknown>;
                if (operation.operationName === 'Tags') {
                    observer.next({data: {tags}});
                } else if (operation.operationName === 'Dashboards') {
                    observer.next({data: {dashboards: []}});
                } else if (operation.operationName === 'QuickAddTagSets') {
                    observer.next({data: {quickAddTagSets: []}});
                } else if (operation.operationName === 'QuickStartPins') {
                    observer.next({data: {quickStartPins: []}});
                } else if (operation.operationName === 'CopyTagsToProfile') {
                    calls.push({operation: operation.operationName, variables});
                    observer.next({
                        data: {
                            copyTagsToProfile: {
                                __typename: 'CopyTagsResult',
                                copied: copyResult.copied,
                                skipped: copyResult.skipped,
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
                            <ProfileContext.Provider
                                value={{
                                    active: options?.active ?? 1,
                                    profiles,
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
        act(() => root.unmount());
        container.remove();
    };
    return {container, calls, unmount};
};

const copyButton = (container: HTMLElement): HTMLButtonElement => {
    const button = Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
        b.textContent?.includes('Copy to profile')
    );
    if (!button) {
        throw new Error('copy button not found');
    }
    return button;
};

const checkboxByLabel = (container: HTMLElement, label: string): HTMLElement => {
    const checkbox = container.querySelector<HTMLElement>(`input[aria-label="${label}"]`);
    if (!checkbox) {
        throw new Error(`checkbox '${label}' not found`);
    }
    return checkbox;
};

it('shows checkboxes only on profile rows', async () => {
    const {container, unmount} = mount([
        tagFixture({key: 'project', profileId: 1}),
        tagFixture({key: 'shared', profileId: null, global: true, globalColor: '#111'}),
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('project'));
        expect(container.querySelectorAll('input[type="checkbox"]')).toHaveLength(2);
        expect(checkboxByLabel(container, 'Select project')).toBeTruthy();
        expect(container.querySelector('input[aria-label="Select shared"]')).toBeNull();
    } finally {
        unmount();
    }
});

it('hides checkboxes in All profiles and with one profile', async () => {
    const allView = mount([tagFixture({key: 'project'})], {active: 'all'});
    try {
        await waitFor(() => expect(allView.container.textContent).toContain('project'));
        expect(allView.container.querySelectorAll('input[type="checkbox"]')).toHaveLength(0);
        expect(allView.container.textContent).not.toContain('Copy to profile');
    } finally {
        allView.unmount();
    }

    const singleProfile = mount([tagFixture({key: 'project'})], {
        profiles: [{id: 1, name: 'Default', timeSpanCount: 0}],
    });
    try {
        await waitFor(() => expect(singleProfile.container.textContent).toContain('project'));
        expect(singleProfile.container.querySelectorAll('input[type="checkbox"]')).toHaveLength(0);
        expect(singleProfile.container.textContent).not.toContain('Copy to profile');
    } finally {
        singleProfile.unmount();
    }
});

it('select-all selects only profile rows and copies only profile keys', async () => {
    const {container, calls, unmount} = mount([
        tagFixture({key: 'project'}),
        tagFixture({key: 'client'}),
        tagFixture({key: 'shared', profileId: null, global: true, globalColor: '#111'}),
    ]);
    try {
        await waitFor(() => expect(container.textContent).toContain('project'));
        await act(async () => {
            checkboxByLabel(container, 'Select all tags').click();
        });
        await flush();
        expect((checkboxByLabel(container, 'Select project') as HTMLInputElement).checked).toBe(true);
        expect((checkboxByLabel(container, 'Select client') as HTMLInputElement).checked).toBe(true);
        expect(container.querySelector('input[aria-label="Select shared"]')).toBeNull();
        expect(copyButton(container).disabled).toBe(false);

        await act(async () => {
            copyButton(container).click();
        });
        await flush();
        const copyDialogButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (b) => b.textContent?.trim() === 'Copy'
        );
        if (!copyDialogButton) {
            throw new Error('dialog copy button not found');
        }
        await act(async () => {
            copyDialogButton.click();
        });
        await waitFor(() => expect(calls).toHaveLength(1));
        expect(calls[0].variables).toEqual({toProfileId: 2, keys: ['project', 'client']});
    } finally {
        unmount();
    }
});

it('opens the copy dialog with only other profiles and reports copied and skipped counts', async () => {
    const {container, calls, unmount} = mount([tagFixture({key: 'project'}), tagFixture({key: 'client'})], {
        copyResult: {copied: ['project'], skipped: ['client']},
    });
    try {
        await waitFor(() => expect(container.textContent).toContain('project'));
        expect(copyButton(container).disabled).toBe(true);
        await act(async () => {
            checkboxByLabel(container, 'Select project').click();
            checkboxByLabel(container, 'Select client').click();
        });
        await flush();
        expect(copyButton(container).disabled).toBe(false);
        await act(async () => {
            copyButton(container).click();
        });
        await flush();
        expect(document.body.textContent).toContain('Copy Tags to Profile');
        expect(document.body.textContent).not.toContain('Default');

        const copyDialogButton = Array.from(document.body.querySelectorAll<HTMLButtonElement>('button')).find(
            (b) => b.textContent?.trim() === 'Copy'
        );
        if (!copyDialogButton) {
            throw new Error('dialog copy button not found');
        }
        await act(async () => {
            copyDialogButton.click();
        });
        await waitFor(() => expect(calls).toHaveLength(1));
        expect(calls[0].variables).toEqual({toProfileId: 2, keys: ['project', 'client']});
        await waitFor(() =>
            expect(document.body.textContent).toContain('Copied 1 tag(s) to Work; skipped 1 already there: client')
        );
    } finally {
        unmount();
    }
});
