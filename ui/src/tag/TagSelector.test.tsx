import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import {TagSelector} from './TagSelector';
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

const setInputValue = (input: HTMLInputElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native input value setter');
    }
    setter.call(input, value);
    input.dispatchEvent(new Event('input', {bubbles: true}));
};

interface MountOptions {
    allowDuplicateKeys?: boolean;
    suggestedValues?: string[];
}

const makeClient = (tagList: TagSelectorEntry['tag'][], options: MountOptions = {}) => {
    return new ApolloClient({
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
                        observer.next({data: {values: options.suggestedValues || []}});
                        observer.complete();
                        return;
                    }
                    observer.next({data: {}});
                    observer.complete();
                })
        ),
    });
};

const makeUnmount = (root: ReturnType<typeof createRoot>, container: HTMLElement) => () => {
    act(() => {
        root.unmount();
    });
    container.remove();
};

const mount = (tagList = tags, selectedEntries = entries(), options: MountOptions = {}) => {
    const client = makeClient(tagList, options);
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    const onSelectedEntriesChanged = vi.fn();
    const onEntryValueEdited = vi.fn().mockResolvedValue(undefined);
    const onEntryDeleted = vi.fn().mockResolvedValue(undefined);
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <TagSelector
                            selectedEntries={selectedEntries}
                            onSelectedEntriesChanged={onSelectedEntriesChanged}
                            allowDuplicateKeys={options.allowDuplicateKeys}
                            editInPlace={true}
                            onEntryValueEdited={onEntryValueEdited}
                            onEntryDeleted={onEntryDeleted}
                        />
                    </ApolloProvider>
                </ThemeProvider>
            </StyledEngineProvider>
        );
    });
    const unmount = makeUnmount(root, container);
    return {container, onSelectedEntriesChanged, onEntryValueEdited, onEntryDeleted, unmount};
};

const StatefulTagSelector = ({
    initialEntries,
    allowDuplicateKeys,
}: {
    initialEntries: TagSelectorEntry[];
    allowDuplicateKeys: boolean;
}) => {
    const [selectedEntries, setSelectedEntries] = React.useState(initialEntries);
    return (
        <TagSelector
            selectedEntries={selectedEntries}
            onSelectedEntriesChanged={setSelectedEntries}
            allowDuplicateKeys={allowDuplicateKeys}
            editInPlace={true}
            onEntryValueEdited={() => Promise.resolve()}
        />
    );
};

const mountStateful = (tagList: TagSelectorEntry['tag'][], initialEntries: TagSelectorEntry[], allowDuplicateKeys = true) => {
    const client = makeClient(tagList);
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <StatefulTagSelector initialEntries={initialEntries} allowDuplicateKeys={allowDuplicateKeys} />
                    </ApolloProvider>
                </ThemeProvider>
            </StyledEngineProvider>
        );
    });
    const unmount = makeUnmount(root, container);
    return {container, unmount};
};

const chip = (label: string): HTMLElement => {
    const element = document.body.querySelector<HTMLElement>(`[aria-label="edit ${label}"]`);
    if (!element) {
        throw new Error(`chip ${label} not found`);
    }
    return element;
};

const editorInput = (): HTMLInputElement => {
    const input = document.body.querySelector<HTMLInputElement>('input[aria-label="Tag value"]');
    if (!input) {
        throw new Error('editor input not found');
    }
    return input;
};

const deleteTagButton = (key: string): HTMLButtonElement => {
    const button = document.body.querySelector<HTMLButtonElement>(`button[aria-label="Delete tag ${key}"]`);
    if (!button) {
        throw new Error(`delete button for ${key} not found`);
    }
    return button;
};

it('saves only the edited value in place without calling onSelectedEntriesChanged', async () => {
    const {onEntryValueEdited, onSelectedEntriesChanged, unmount} = mount();
    try {
        await flush();
        await act(async () => {
            chip('a:1').click();
        });
        const input = editorInput();
        expect(input.value).toBe('1');
        await act(async () => {
            setInputValue(input, '9');
            input.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onSelectedEntriesChanged).not.toHaveBeenCalled();
        expect(onEntryValueEdited).toHaveBeenCalledTimes(1);
        const saved = onEntryValueEdited.mock.calls[0][0] as TagSelectorEntry[];
        expect(saved.map((e) => `${e.tag.key}:${e.value}`)).toEqual(['a:9', 'b:2', 'c:3']);
    } finally {
        unmount();
    }
});

it('keeps ctrl+click deletion working', async () => {
    const {onEntryValueEdited, onSelectedEntriesChanged, unmount} = mount();
    try {
        await flush();
        await act(async () => {
            chip('b:2').dispatchEvent(new MouseEvent('click', {bubbles: true, ctrlKey: true}));
        });
        await flush();
        expect(onEntryValueEdited).not.toHaveBeenCalled();
        expect(onSelectedEntriesChanged).toHaveBeenCalledTimes(1);
        const remaining = onSelectedEntriesChanged.mock.calls[0][0] as TagSelectorEntry[];
        expect(remaining.map((e) => `${e.tag.key}:${e.value}`)).toEqual(['a:1', 'c:3']);
    } finally {
        unmount();
    }
});

it('preserves typed draft text when opening and cancelling the editor', async () => {
    const {unmount} = mount();
    try {
        await flush();
        const draftInput = document.body.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!draftInput) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            setInputValue(draftInput, 'draft');
        });
        await act(async () => {
            chip('a:1').click();
        });
        expect(draftInput.value).toBe('draft');
        const input = editorInput();
        await act(async () => {
            input.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(draftInput.value).toBe('draft');
    } finally {
        unmount();
    }
});

it('shows a description under a suggestion only when non-empty', async () => {
    const suggestionTags: TagSelectorEntry['tag'][] = [
        {
            __typename: 'TagDefinition',
            key: 'alpha',
            color: 'red',
            description: 'Use for alpha work',
            profileId: 1,
            global: false,
            globalColor: null,
            hidden: false,
            overrides: [],
        },
        {
            __typename: 'TagDefinition',
            key: 'beta',
            color: 'green',
            description: '',
            profileId: 1,
            global: false,
            globalColor: null,
            hidden: false,
            overrides: [],
        },
    ];
    const {container, unmount} = mount(suggestionTags, []);
    try {
        await flush();
        const input = container.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!input) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            input.focus();
        });
        await act(async () => {
            setInputValue(input, 'alpha');
        });
        await flush();
        const alphaItems = document.body.querySelectorAll<HTMLElement>('.MuiMenuItem-root');
        expect(alphaItems).toHaveLength(1);
        expect(alphaItems[0].textContent).toContain('alpha');
        expect(alphaItems[0].textContent).toContain('Use for alpha work');
        expect(alphaItems[0].style.flexDirection).toBe('column');
        expect(alphaItems[0].querySelector('.MuiTypography-caption')?.textContent).toBe('Use for alpha work');

        await act(async () => {
            setInputValue(input, 'beta');
        });
        await flush();
        const betaItems = document.body.querySelectorAll<HTMLElement>('.MuiMenuItem-root');
        expect(betaItems).toHaveLength(1);
        expect(betaItems[0].textContent).toBe('beta:');
        expect(betaItems[0].querySelector('.MuiTypography-caption')).toBeNull();
    } finally {
        unmount();
    }
});

it('passes the remaining tags to onEntryDeleted when deleting from the editor', async () => {
    const {onEntryDeleted, onEntryValueEdited, onSelectedEntriesChanged, unmount} = mount();
    try {
        await flush();
        await act(async () => {
            chip('b:2').click();
        });
        await act(async () => {
            deleteTagButton('b').click();
        });
        await flush();
        expect(onSelectedEntriesChanged).not.toHaveBeenCalled();
        expect(onEntryValueEdited).not.toHaveBeenCalled();
        expect(onEntryDeleted).toHaveBeenCalledTimes(1);
        const remaining = onEntryDeleted.mock.calls[0][0] as TagSelectorEntry[];
        expect(remaining.map((e) => `${e.tag.key}:${e.value}`)).toEqual(['a:1', 'c:3']);
    } finally {
        unmount();
    }
});

it('preserves typed draft text when deleting a tag from the editor', async () => {
    const {onEntryDeleted, unmount} = mount();
    try {
        await flush();
        const draftInput = document.body.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!draftInput) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            setInputValue(draftInput, 'draft');
        });
        await act(async () => {
            chip('b:2').click();
        });
        expect(draftInput.value).toBe('draft');
        await act(async () => {
            deleteTagButton('b').click();
        });
        await flush();
        expect(onEntryDeleted).toHaveBeenCalledTimes(1);
        expect(draftInput.value).toBe('draft');
    } finally {
        unmount();
    }
});

it('keeps the inline variant without an outline and portals suggestions outside its container', async () => {
    const {container, unmount} = mount(tags, []);
    try {
        await flush();
        expect(document.body.querySelector('.MuiOutlinedInput-root')).toBeNull();
        const input = container.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!input) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            input.focus();
        });
        await act(async () => {
            setInputValue(input, 'a');
        });
        await flush();
        const list = document.body.querySelector<HTMLElement>('[data-testid="tag-suggestions"]');
        expect(list).not.toBeNull();
        expect(container.contains(list)).toBe(false);
        expect(document.body.contains(list)).toBe(true);
    } finally {
        unmount();
    }
});

it('keeps the chip and the editor open when deleting fails', async () => {
    const {onEntryDeleted, unmount} = mount();
    try {
        onEntryDeleted.mockRejectedValueOnce(new Error('delete failed'));
        await flush();
        await act(async () => {
            chip('b:2').click();
        });
        await act(async () => {
            deleteTagButton('b').click();
        });
        await flush();
        expect(onEntryDeleted).toHaveBeenCalledTimes(1);
        expect(chip('b:2')).toBeDefined();
        expect(document.body.textContent).toContain('delete failed');
        expect(editorInput().value).toBe('2');
    } finally {
        unmount();
    }
});

it('lets a span tag input add two values for the same key and renders both chips', async () => {
    const petTags: TagSelectorEntry['tag'][] = [
        {
            __typename: 'TagDefinition',
            key: 'pet',
            color: 'green',
            description: '',
            profileId: 1,
            global: false,
            globalColor: null,
            hidden: false,
            overrides: [],
        },
    ];
    const {container, unmount} = mountStateful(petTags, []);
    try {
        await flush();
        const input = container.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!input) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            setInputValue(input, 'pet:a ');
        });
        await flush();
        await act(async () => {
            setInputValue(input, 'pet:b ');
        });
        await flush();
        expect(chip('pet:a')).toBeDefined();
        expect(chip('pet:b')).toBeDefined();
    } finally {
        unmount();
    }
});

it('suggests unused values of an already selected key when duplicate keys are allowed', async () => {
    const petTags: TagSelectorEntry['tag'][] = [
        {
            __typename: 'TagDefinition',
            key: 'pet',
            color: 'green',
            description: '',
            profileId: 1,
            global: false,
            globalColor: null,
            hidden: false,
            overrides: [],
        },
    ];
    const selected = [{tag: petTags[0], value: 'a'}];
    const {container, unmount} = mount(petTags, selected, {allowDuplicateKeys: true, suggestedValues: ['a', 'b']});
    try {
        await flush();
        const input = container.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
        if (!input) {
            throw new Error('tag input not found');
        }
        await act(async () => {
            input.focus();
        });
        await act(async () => {
            setInputValue(input, 'pet:');
        });
        await flush();
        const items = Array.from(document.body.querySelectorAll<HTMLElement>('.MuiMenuItem-root')).map(
            (item) => item.textContent
        );
        expect(items).toContain('pet:b');
        expect(items).not.toContain('pet:a');
    } finally {
        unmount();
    }
});
