import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import Dialog from '@mui/material/Dialog';
import DialogContent from '@mui/material/DialogContent';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {FormTagSelector} from './FormTagSelector';
import {TagSelectorEntry, toTagSelectorEntry} from './tagSelectorEntry';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const tags: TagSelectorEntry['tag'][] = [
    {
        __typename: 'TagDefinition',
        key: 'a',
        color: 'red',
        description: '',
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    },
    {
        __typename: 'TagDefinition',
        key: 'b',
        color: 'green',
        description: '',
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    },
    {
        __typename: 'TagDefinition',
        key: 'c',
        color: 'blue',
        description: '',
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    },
];

const entries = (): TagSelectorEntry[] =>
    toTagSelectorEntry(tags, [
        {key: 'a', value: '1'},
        {key: 'b', value: '2'},
        {key: 'c', value: '3'},
    ]);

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

interface HarnessProps {
    initialEntries?: TagSelectorEntry[];
    createTags?: boolean;
    onlySelectKeys?: boolean;
    allowDuplicateKeys?: boolean;
    required?: boolean;
    onChanged?: (entries: TagSelectorEntry[]) => void;
}

const Harness: React.FC<HarnessProps> = ({
    initialEntries = [],
    createTags = true,
    onlySelectKeys = false,
    allowDuplicateKeys = false,
    required = true,
    onChanged,
}) => {
    const [selectedEntries, setSelectedEntries] = React.useState<TagSelectorEntry[]>(initialEntries);
    return (
        <FormTagSelector
            label="Tags"
            required={required}
            createTags={createTags}
            onlySelectKeys={onlySelectKeys}
            allowDuplicateKeys={allowDuplicateKeys}
            selectedEntries={selectedEntries}
            onSelectedEntriesChanged={(next) => {
                setSelectedEntries(next);
                onChanged?.(next);
            }}
        />
    );
};

const mount = (props: HarnessProps = {}, options: {inDialog?: boolean; tagList?: TagSelectorEntry['tag'][]} = {}) => {
    const inDialog = options.inDialog ?? true;
    const tagList = options.tagList || tags;
    const client = new ApolloClient({
        cache: new InMemoryCache(),
        link: new ApolloLink(
            (operation) =>
                new Observable((observer) => {
                    if (operation.operationName === 'Tags') {
                        observer.next({data: {tags: tagList.map((tag) => ({usages: 0, ...tag}))}});
                        observer.complete();
                        return;
                    }
                    if (operation.operationName === 'SuggestTagValue') {
                        observer.next({data: {values: []}});
                        observer.complete();
                        return;
                    }
                    observer.next({data: {}});
                    observer.complete();
                })
        ),
    });
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    const selector = <Harness {...props} />;
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <SnackbarProvider>
                            {inDialog ? (
                                <Dialog open={true}>
                                    <DialogContent>{selector}</DialogContent>
                                </Dialog>
                            ) : (
                                selector
                            )}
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
        document.body.innerHTML = '';
    };
    return {container, unmount};
};

const tagInput = (): HTMLInputElement => {
    const input = document.body.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
    if (!input) {
        throw new Error('tag input not found');
    }
    return input;
};

const suggestions = (): HTMLElement | null => document.body.querySelector<HTMLElement>('[data-testid="tag-suggestions"]');

const focusAndType = async (value: string) => {
    await flush();
    const input = tagInput();
    await act(async () => {
        input.focus();
    });
    if (value) {
        await act(async () => {
            setInputValue(input, value);
        });
    }
    await flush();
};

it('portals the suggestion list outside the dialog content', async () => {
    const {unmount} = mount();
    try {
        await focusAndType('a');
        const list = suggestions();
        expect(list).not.toBeNull();
        expect(list?.closest('.MuiDialogContent-root')).toBeNull();
        expect(list?.closest('.MuiDialog-paper')).toBeNull();
        expect(list?.closest('[role="dialog"]')).toBeNull();
        expect(document.body.contains(list)).toBe(true);
        expect(document.body.textContent).toContain('a:');
    } finally {
        unmount();
    }
});

it('renders the outlined form field matching Name semantics', async () => {
    const {unmount} = mount();
    try {
        await flush();
        const root = document.body.querySelector<HTMLElement>('.MuiOutlinedInput-root');
        expect(root).not.toBeNull();
        const input = tagInput();
        const label = document.body.querySelector<HTMLLabelElement>('label[for]');
        expect(label).not.toBeNull();
        expect(label?.getAttribute('for')).toBe(input.id);
        expect(label?.textContent).toContain('Tags');
        expect(label?.querySelector('.MuiFormLabel-asterisk')).not.toBeNull();
        expect(label?.getAttribute('data-shrink')).toBe('false');
        const legend = document.body.querySelector<HTMLElement>('.MuiOutlinedInput-notchedOutline legend');
        expect(legend?.textContent).toContain('Tags');
        expect(window.getComputedStyle(legend as HTMLElement).maxWidth).toBe('0.01px');
        expect(root?.className).toContain('outlinedPlaceholderHidden');
        expect(root?.getAttribute('data-mui-internal-clone-element')).toBe('true');

        await act(async () => {
            root?.click();
        });
        expect(document.activeElement).toBe(input);
        expect(label?.getAttribute('data-shrink')).toBe('true');
    } finally {
        unmount();
    }
});

it('floats the label and notches the outline when chips are present', async () => {
    const {unmount} = mount({initialEntries: entries()});
    try {
        await flush();
        const label = document.body.querySelector<HTMLLabelElement>('label[for]');
        expect(label?.getAttribute('data-shrink')).toBe('true');
        const legend = document.body.querySelector<HTMLElement>('.MuiOutlinedInput-notchedOutline legend');
        expect(legend).not.toBeNull();
        expect(window.getComputedStyle(legend as HTMLElement).maxWidth).toBe('100%');
        expect(document.body.querySelectorAll('.MuiChip-root')).toHaveLength(3);
    } finally {
        unmount();
    }
});

it('supports keyboard navigation and selection', async () => {
    const onChanged = vi.fn();
    const {unmount} = mount({createTags: false, onlySelectKeys: true, onChanged});
    try {
        await focusAndType('');
        const selected = () => suggestions()?.querySelector<HTMLElement>('.Mui-selected')?.textContent;
        expect(selected()).toBe('a');

        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'ArrowDown', bubbles: true, cancelable: true}));
        });
        expect(selected()).toBe('b');
        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'ArrowUp', bubbles: true, cancelable: true}));
        });
        expect(selected()).toBe('a');
        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'ArrowUp', bubbles: true, cancelable: true}));
        });
        expect(selected()).toBe('c');

        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onChanged).toHaveBeenCalledTimes(1);
        expect((onChanged.mock.calls[0][0] as TagSelectorEntry[]).map((e) => e.tag.key)).toEqual(['c']);
        expect(suggestions()).toBeNull();

        await act(async () => {
            setInputValue(tagInput(), 'a');
        });
        await flush();
        expect(suggestions()).not.toBeNull();
        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true}));
        });
        expect(suggestions()).toBeNull();

        await act(async () => {
            setInputValue(tagInput(), 'b');
        });
        await flush();
        expect(suggestions()).not.toBeNull();
        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'ArrowDown', bubbles: true, cancelable: true}));
        });
        await act(async () => {
            tagInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', bubbles: true, cancelable: true}));
        });
        expect(suggestions()).toBeNull();
    } finally {
        unmount();
    }
});

it('closes the list after selecting a complete value suggestion', async () => {
    const onChanged = vi.fn();
    const {unmount} = mount({createTags: true, onChanged});
    try {
        await focusAndType('a:1');
        await waitFor(() => expect(suggestions()?.textContent).toContain('a:1'));
        const item = suggestions()?.querySelector<HTMLElement>('.MuiMenuItem-root');
        await act(async () => {
            item?.click();
        });
        await flush();
        expect(suggestions()).toBeNull();
        expect((onChanged.mock.calls[0][0] as TagSelectorEntry[]).map((e) => `${e.tag.key}:${e.value}`)).toEqual(['a:1']);
    } finally {
        unmount();
    }
});

it('keeps the list open and focus on the input after clicking a suggestion', async () => {
    const {unmount} = mount({createTags: false});
    try {
        await focusAndType('');
        const item = suggestions()?.querySelector<HTMLElement>('.MuiMenuItem-root');
        expect(item?.textContent).toBe('a:');
        await act(async () => {
            item?.dispatchEvent(new MouseEvent('mousedown', {bubbles: true, cancelable: true}));
            item?.click();
        });
        await flush();
        expect(tagInput().value).toBe('a:');
        expect(suggestions()).not.toBeNull();
        expect(document.activeElement).toBe(tagInput());

        await act(async () => {
            document.body.dispatchEvent(new MouseEvent('click', {bubbles: true}));
        });
        await flush();
        expect(suggestions()).toBeNull();
    } finally {
        unmount();
    }
});

it('opens the create tag dialog and hides the suggestion list while it is open', async () => {
    const {unmount} = mount({createTags: true});
    try {
        await focusAndType('newtag');
        expect(suggestions()?.textContent).toContain("Create tag 'newtag'");
        const item = suggestions()?.querySelector<HTMLElement>('.MuiMenuItem-root');
        await act(async () => {
            item?.click();
        });
        await flush();
        expect(document.body.textContent).toContain('Create Tag');
        expect(suggestions()).toBeNull();
    } finally {
        unmount();
    }
});

it('does not offer to create a tag when createTags is false', async () => {
    const {unmount} = mount({createTags: false});
    try {
        await focusAndType('newtag');
        expect(suggestions()?.textContent || '').not.toContain("Create tag 'newtag'");
    } finally {
        unmount();
    }
});

it('closes the suggestion list after space completes a tag and reopens when typing', async () => {
    const {unmount} = mount({createTags: false});
    try {
        await focusAndType('');
        expect(suggestions()).not.toBeNull();
        await act(async () => {
            setInputValue(tagInput(), 'a:1 ');
        });
        await flush();
        expect(suggestions()).toBeNull();
        expect(document.body.textContent).toContain('a:1');
        await act(async () => {
            setInputValue(tagInput(), 'b');
        });
        await flush();
        expect(suggestions()).not.toBeNull();
    } finally {
        unmount();
    }
});

it('shows the error tooltip with an aria association and no Tooltip forwarding error', async () => {
    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
    const {unmount} = mount();
    try {
        await focusAndType('unknown:x ');
        await waitFor(() => expect(document.body.textContent).toContain("'unknown' does not exist"));
        const root = document.body.querySelector<HTMLElement>('.MuiOutlinedInput-root');
        expect(root?.getAttribute('data-mui-internal-clone-element')).toBe('true');
        const tooltip = document.body.querySelector<HTMLElement>('[role="tooltip"]');
        expect(tooltip).not.toBeNull();
        const labelledBy = root?.getAttribute('aria-labelledby');
        expect(labelledBy).toBeTruthy();
        expect(document.getElementById(labelledBy || '')).not.toBeNull();
        expect(errorSpy.mock.calls.map((call) => String(call[0])).join('\n')).not.toContain('not forwarding');
    } finally {
        errorSpy.mockRestore();
        unmount();
    }
});
