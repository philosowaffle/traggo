import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {MergeAccountDialog, MergeUserOption} from './MergeAccountDialog';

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

const stubOidc = (info: {enabled: boolean; passwordLogin: boolean}) => {
    vi.stubGlobal(
        'fetch',
        vi.fn(() =>
            Promise.resolve({
                ok: true,
                json: () => Promise.resolve(info),
            })
        )
    );
};

afterEach(() => {
    vi.unstubAllGlobals();
});

type MergeCall = {operation: string; variables: Record<string, unknown>};
type ProfileResult = {
    sourceProfileId: number;
    sourceProfileName: string;
    targetProfileId?: number | null;
    targetProfileName: string;
    newProfile: boolean;
    timeSpans: number;
    tags: number;
    dashboards: number;
    quickAddTagSets: number;
    conflictingTagKeys: string[];
    renamedDashboards: Array<{from: string; to: string}>;
    renamedQuickAddTagSets: Array<{from: string; to: string}>;
};
type MergeResult = {
    dryRun: boolean;
    sourceUsername: string;
    targetUsername: string;
    timeSpans: number;
    tags: number;
    dashboards: number;
    quickAddTagSets: number;
    devicesRevoked: number;
    targetProfiles: Array<{id: number; name: string; timeSpanCount: number}>;
    profiles: ProfileResult[];
};

const defaultProfiles = (result: MergeResult): ProfileResult[] => {
    const hasWorkMapping = result.profiles.some((p) => p.sourceProfileId === 11 && p.targetProfileId === 1);
    let workTargetProfileId: number | null = 21;
    if (hasWorkMapping) {
        workTargetProfileId = 1;
    } else if (result.dryRun) {
        workTargetProfileId = null;
    }
    return [
        {
            sourceProfileId: 10,
            sourceProfileName: 'Default',
            targetProfileId: result.dryRun ? null : 20,
            targetProfileName: result.sourceUsername,
            newProfile: true,
            timeSpans: 2,
            tags: 1,
            dashboards: 1,
            quickAddTagSets: 1,
            conflictingTagKeys: [],
            renamedDashboards: [],
            renamedQuickAddTagSets: [],
        },
        {
            sourceProfileId: 11,
            sourceProfileName: 'Work',
            targetProfileId: workTargetProfileId,
            targetProfileName: hasWorkMapping ? 'Work' : `${result.sourceUsername} - Work`,
            newProfile: !hasWorkMapping,
            timeSpans: 1,
            tags: hasWorkMapping ? 0 : 1,
            dashboards: hasWorkMapping ? 1 : 0,
            quickAddTagSets: 0,
            conflictingTagKeys: hasWorkMapping ? ['project'] : [],
            renamedDashboards: hasWorkMapping ? [{from: 'Dash', to: 'Dash (2)'}] : [],
            renamedQuickAddTagSets: [],
        },
    ];
};

const baseResult = (operation: string, variables: Record<string, unknown>): MergeResult => {
    const sourceUsername =
        operation === 'MergeAccount'
            ? (variables.username as string)
            : ({2: 'alice', 3: 'bob'}[variables.sourceId as number] ?? 'source');
    const targetUsername =
        operation === 'MergeAccount' ? 'me' : ({2: 'alice', 3: 'bob'}[variables.targetId as number] ?? 'target');
    const result: MergeResult = {
        dryRun: variables.dryRun as boolean,
        sourceUsername,
        targetUsername,
        timeSpans: 3,
        tags: 2,
        dashboards: 1,
        quickAddTagSets: 1,
        devicesRevoked: 2,
        targetProfiles: [{id: 1, name: 'Work', timeSpanCount: 5}],
        profiles: [],
    };
    const mappings = (variables.mappings as Array<Record<string, unknown>>) ?? [];
    result.profiles = defaultProfiles(result).map((profile) => {
        const mapping = mappings.find((m) => m.sourceProfileId === profile.sourceProfileId);
        if (mapping && mapping.targetProfileId === 1) {
            return {
                ...profile,
                targetProfileId: 1,
                targetProfileName: 'Work',
                newProfile: false,
                tags: 0,
                dashboards: 1,
                conflictingTagKeys: ['project'],
                renamedDashboards: [{from: 'Dash', to: 'Dash (2)'}],
            };
        }
        if (mapping && typeof mapping.newProfileName === 'string') {
            return {...profile, targetProfileName: mapping.newProfileName};
        }
        return profile;
    });
    return result;
};

const mount = (
    props: {
        mode: 'self' | 'admin';
        users?: MergeUserOption[];
        initialSourceId?: number;
    },
    respond: (operation: string, variables: Record<string, unknown>) => MergeResult = baseResult
) => {
    const calls: MergeCall[] = [];
    const link = new ApolloLink(
        (operation) =>
            new Observable((observer) => {
                const variables = operation.variables as Record<string, unknown>;
                if (operation.operationName === 'MergeAccount' || operation.operationName === 'MergeUsers') {
                    calls.push({
                        operation: operation.operationName,
                        variables: JSON.parse(JSON.stringify(variables)),
                    });
                    const field = operation.operationName === 'MergeAccount' ? 'mergeAccount' : 'mergeUsers';
                    observer.next({
                        data: {
                            [field]: {__typename: 'AccountMergeResult', ...respond(operation.operationName, variables)},
                        },
                    });
                } else {
                    observer.next({data: {}});
                }
                observer.complete();
            })
    );
    const client = new ApolloClient({cache: new InMemoryCache(), link});
    const resetStore = vi.fn(() => Promise.resolve());
    client.resetStore = resetStore as unknown as typeof client.resetStore;
    const close = vi.fn();
    const onMerged = vi.fn();
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <SnackbarProvider>
                            <MergeAccountDialog open={true} close={close} onMerged={onMerged} {...props} />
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
    return {calls, close, onMerged, resetStore, unmount};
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

const setInputValue = (input: HTMLInputElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native input value setter');
    }
    setter.call(input, value);
    input.dispatchEvent(new Event('input', {bubbles: true}));
};

const inputByLabel = (root: ParentNode, label: string): HTMLInputElement => {
    const input = root.querySelector<HTMLInputElement>(`input[aria-label="${label}"]`);
    if (!input) {
        throw new Error(`input '${label}' not found`);
    }
    return input;
};

const selectByLabel = (root: ParentNode, label: string): HTMLSelectElement => {
    const select = root.querySelector<HTMLSelectElement>(`select[aria-label="${label}"]`);
    if (!select) {
        throw new Error(`select '${label}' not found`);
    }
    return select;
};

const selectValue = (select: HTMLSelectElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native select value setter');
    }
    setter.call(select, value);
    select.dispatchEvent(new Event('change', {bubbles: true}));
};

it('previews, re-runs the dry run on a mapping change, and merges after confirmation', async () => {
    stubOidc({enabled: false, passwordLogin: true});
    const {calls, close, resetStore, unmount} = mount({mode: 'self'});
    try {
        await waitFor(() => expect(dialog().textContent).toContain('Merge another account'));
        await act(async () => {
            setInputValue(inputByLabel(dialog(), 'Source username'), 'other');
            setInputValue(inputByLabel(dialog(), 'Source password'), 'secret');
        });
        await act(async () => {
            buttonByText(dialog(), 'Continue').click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('other will be deleted'));
        expect(calls).toEqual([
            {
                operation: 'MergeAccount',
                variables: {username: 'other', pass: 'secret', mappings: [], dryRun: true},
            },
        ]);
        expect(dialog().textContent).toContain('3 time entries, 2 tags, 1 dashboards and 1 quick-add sets will move.');
        expect(dialog().textContent).toContain('2 devices/API tokens revoked; settings not kept.');
        expect(selectByLabel(dialog(), 'Destination for Default').value).toBe('new');
        expect(inputByLabel(dialog(), 'New profile name for Default').value).toBe('other');
        expect(inputByLabel(dialog(), 'New profile name for Work').value).toBe('other - Work');

        // Pick an existing profile as a destination; the dry run runs again with the mapping.
        await act(async () => {
            selectValue(selectByLabel(dialog(), 'Destination for Work'), '1');
        });
        await waitFor(() =>
            expect(dialog().textContent).toContain('Conflicting tag keys (destination definition kept): project')
        );
        expect(dialog().textContent).toContain('Dashboard renamed: Dash → Dash (2)');
        expect(calls).toHaveLength(2);
        expect(calls[1]).toEqual({
            operation: 'MergeAccount',
            variables: {
                username: 'other',
                pass: 'secret',
                mappings: [
                    {sourceProfileId: 10, newProfileName: 'other'},
                    {sourceProfileId: 11, targetProfileId: 1},
                ],
                dryRun: true,
            },
        });

        await act(async () => {
            buttonByText(dialog(), 'Confirm merge').click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('other was merged into me.'));
        expect(calls).toHaveLength(3);
        expect(calls[2]).toEqual({
            operation: 'MergeAccount',
            variables: {
                username: 'other',
                pass: 'secret',
                mappings: [
                    {sourceProfileId: 10, newProfileName: 'other'},
                    {sourceProfileId: 11, targetProfileId: 1},
                ],
                dryRun: false,
            },
        });
        expect(dialog().textContent).toContain('other has been deleted');
        expect(dialog().textContent).toContain('2 devices/API tokens were revoked');
        await flush();
        expect(resetStore).toHaveBeenCalled();
        await act(async () => {
            buttonByText(dialog(), 'Close').click();
        });
        expect(close).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('shows the SSO warning when OIDC is enabled', async () => {
    stubOidc({enabled: true, passwordLogin: true});
    const {unmount} = mount({mode: 'self'});
    try {
        await waitFor(() => expect(dialog().textContent).toContain('Merge another account'));
        await act(async () => {
            setInputValue(inputByLabel(dialog(), 'Source username'), 'other');
            setInputValue(inputByLabel(dialog(), 'Source password'), 'secret');
        });
        await act(async () => {
            buttonByText(dialog(), 'Continue').click();
        });
        await waitFor(() =>
            expect(dialog().textContent).toContain('If other signs in with SSO, that sign-in will no longer reach this data.')
        );
    } finally {
        unmount();
    }
});

it('merges in admin mode with the source preset', async () => {
    stubOidc({enabled: false, passwordLogin: true});
    const users = [
        {id: 1, name: 'admin'},
        {id: 2, name: 'alice'},
        {id: 3, name: 'bob'},
    ];
    const {calls, onMerged, unmount} = mount({mode: 'admin', users, initialSourceId: 2});
    try {
        await waitFor(() => expect(dialog().textContent).toContain('Merge user account'));
        expect(selectByLabel(dialog(), 'Source account').value).toBe('2');
        await act(async () => {
            selectValue(selectByLabel(dialog(), 'Target account'), '3');
        });
        await act(async () => {
            buttonByText(dialog(), 'Continue').click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('alice will be deleted'));
        expect(calls[0]).toEqual({
            operation: 'MergeUsers',
            variables: {sourceId: 2, targetId: 3, mappings: [], dryRun: true},
        });
        expect(dialog().textContent).toContain('Default → alice (new profile)');

        await act(async () => {
            buttonByText(dialog(), 'Confirm merge').click();
        });
        await waitFor(() => expect(dialog().textContent).toContain('alice was merged into bob.'));
        expect(calls[1]).toEqual({
            operation: 'MergeUsers',
            variables: {
                sourceId: 2,
                targetId: 3,
                mappings: [
                    {sourceProfileId: 10, newProfileName: 'alice'},
                    {sourceProfileId: 11, newProfileName: 'alice - Work'},
                ],
                dryRun: false,
            },
        });
        expect(onMerged).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('keeps admin account labels shrunk when no account is selected', async () => {
    stubOidc({enabled: false, passwordLogin: true});
    const users = [
        {id: 1, name: 'admin'},
        {id: 2, name: 'alice'},
        {id: 3, name: 'bob'},
    ];
    const {unmount} = mount({mode: 'admin', users});
    try {
        await waitFor(() => expect(dialog().textContent).toContain('Merge user account'));
        const assertLabelsShrunkAndNotched = () => {
            for (const id of ['merge-source-label', 'merge-target-label']) {
                const label = dialog().querySelector<HTMLLabelElement>(`#${id}`);
                expect(label).not.toBeNull();
                expect(label?.getAttribute('data-shrink')).toBe('true');
                const legend = label
                    ?.closest('.MuiFormControl-root')
                    ?.querySelector<HTMLElement>('.MuiOutlinedInput-notchedOutline legend');
                expect(legend).not.toBeNull();
                expect(window.getComputedStyle(legend as HTMLElement).maxWidth).toBe('100%');
            }
        };
        assertLabelsShrunkAndNotched();
        for (const name of ['Source account', 'Target account']) {
            const select = selectByLabel(dialog(), name);
            expect(select.value).toBe('');
            const placeholder = Array.from(select.options).find((option) => option.value === '');
            expect(placeholder?.textContent).toBe('Select an account');
            expect(placeholder?.disabled).toBe(true);
        }

        await act(async () => {
            selectValue(selectByLabel(dialog(), 'Source account'), '2');
        });
        assertLabelsShrunkAndNotched();
        expect(selectByLabel(dialog(), 'Source account').value).toBe('2');

        await act(async () => {
            selectValue(selectByLabel(dialog(), 'Target account'), '3');
        });
        assertLabelsShrunkAndNotched();
        expect(selectByLabel(dialog(), 'Target account').value).toBe('3');
    } finally {
        unmount();
    }
});
