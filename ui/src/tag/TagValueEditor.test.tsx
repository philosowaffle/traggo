import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {TagValueEditor} from './TagValueEditor';
import {TagSelectorEntry} from './tagSelectorEntry';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const entry = (): TagSelectorEntry => ({
    tag: {
        __typename: 'TagDefinition',
        key: 'project',
        color: 'red',
        description: '',
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    },
    value: 'old',
});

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

const mount = (onSave: (value: string) => Promise<void>, values: string[] = [], onDelete?: () => Promise<void>) => {
    const client = new ApolloClient({
        cache: new InMemoryCache(),
        link: new ApolloLink(
            (operation) =>
                new Observable((observer) => {
                    if (operation.operationName === 'SuggestTagValue') {
                        observer.next({data: {values}});
                        observer.complete();
                        return;
                    }
                    observer.next({data: {}});
                    observer.complete();
                })
        ),
    });
    const anchor = document.createElement('div');
    document.body.appendChild(anchor);
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    const onClose = vi.fn();
    act(() => {
        root.render(
            <ApolloProvider client={client}>
                <TagValueEditor anchorEl={anchor} entry={entry()} onSave={onSave} onDelete={onDelete} onClose={onClose} />
            </ApolloProvider>
        );
    });
    const unmount = () => {
        act(() => {
            root.unmount();
        });
        container.remove();
        anchor.remove();
    };
    return {onClose, unmount};
};

const editorInput = (): HTMLInputElement => {
    const input = document.body.querySelector<HTMLInputElement>('input[aria-label="Tag value"]');
    if (!input) {
        throw new Error('editor input not found');
    }
    return input;
};

const deleteButton = (): HTMLButtonElement | null =>
    document.body.querySelector<HTMLButtonElement>('button[aria-label="Delete tag project"]');

const buttonByText = (text: string): HTMLButtonElement => {
    const button = [...document.body.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent === text);
    if (!button) {
        throw new Error(`button ${text} not found`);
    }
    return button;
};

it('prefills the current value and shows the key', () => {
    const {unmount} = mount(vi.fn().mockResolvedValue(undefined));
    try {
        expect(editorInput().value).toBe('old');
        expect(document.body.textContent).toContain('project:');
    } finally {
        unmount();
    }
});

it('saves a new value on Enter once and closes on success', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const {onClose, unmount} = mount(onSave);
    try {
        const input = editorInput();
        await act(async () => {
            setInputValue(input, ' new ');
        });
        await act(async () => {
            input.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onSave).toHaveBeenCalledTimes(1);
        expect(onSave).toHaveBeenCalledWith('new');
        expect(onClose).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('closes without saving on Escape', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const {onClose, unmount} = mount(onSave);
    try {
        const input = editorInput();
        await act(async () => {
            setInputValue(input, 'changed');
            input.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onSave).not.toHaveBeenCalled();
        expect(onClose).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('rejects an empty value with an error and no save', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const {unmount} = mount(onSave);
    try {
        const input = editorInput();
        await act(async () => {
            setInputValue(input, '   ');
        });
        const form = document.body.querySelector('form');
        await act(async () => {
            form?.dispatchEvent(new Event('submit', {bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onSave).not.toHaveBeenCalled();
        expect(document.body.textContent).toContain('enter a value');
    } finally {
        unmount();
    }
});

it('closes without saving when the value is unchanged', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const {onClose, unmount} = mount(onSave);
    try {
        const input = editorInput();
        await act(async () => {
            input.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onSave).not.toHaveBeenCalled();
        expect(onClose).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('stays open and shows the error when saving fails', async () => {
    const onSave = vi.fn().mockRejectedValue(new Error('boom'));
    const {onClose, unmount} = mount(onSave);
    try {
        const input = editorInput();
        await act(async () => {
            setInputValue(input, 'new');
            input.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true, cancelable: true}));
        });
        await flush();
        expect(onSave).toHaveBeenCalledWith('new');
        expect(onClose).not.toHaveBeenCalled();
        expect(document.body.textContent).toContain('boom');
    } finally {
        unmount();
    }
});

it('offers suggestions that fill the field without saving', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const {unmount} = mount(onSave, ['alpha', 'beta']);
    try {
        await flush();
        const suggestion = [...document.body.querySelectorAll<HTMLElement>('li')].find((el) => el.textContent === 'alpha');
        expect(suggestion).toBeDefined();
        await act(async () => {
            suggestion?.click();
        });
        expect(editorInput().value).toBe('alpha');
        expect(onSave).not.toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('hides the Delete button when onDelete is omitted', () => {
    const {unmount} = mount(vi.fn().mockResolvedValue(undefined));
    try {
        expect(deleteButton()).toBeNull();
        expect(document.body.textContent).not.toContain('Delete tag');
    } finally {
        unmount();
    }
});

it('calls onDelete once without saving and closes on success', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const onDelete = vi.fn().mockResolvedValue(undefined);
    const {onClose, unmount} = mount(onSave, [], onDelete);
    try {
        const button = deleteButton();
        expect(button).not.toBeNull();
        expect(button?.textContent).toBe('Delete tag');
        await act(async () => {
            button?.click();
        });
        await flush();
        expect(onDelete).toHaveBeenCalledTimes(1);
        expect(onSave).not.toHaveBeenCalled();
        expect(onClose).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('disables controls and ignores Escape while deleting is pending', async () => {
    let resolveDelete: () => void = () => {};
    const onDelete = vi.fn(
        () =>
            new Promise<void>((resolve) => {
                resolveDelete = resolve;
            })
    );
    const {onClose, unmount} = mount(vi.fn().mockResolvedValue(undefined), [], onDelete);
    try {
        await act(async () => {
            deleteButton()?.click();
        });
        expect(onDelete).toHaveBeenCalledTimes(1);
        expect(editorInput().disabled).toBe(true);
        expect(deleteButton()?.disabled).toBe(true);
        expect(buttonByText('Cancel').disabled).toBe(true);
        expect(buttonByText('Save').disabled).toBe(true);

        await act(async () => {
            editorInput().dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true}));
        });
        expect(onClose).not.toHaveBeenCalled();

        await act(async () => {
            resolveDelete();
        });
        await flush();
        expect(onClose).toHaveBeenCalled();
    } finally {
        unmount();
    }
});

it('stays open and shows the error when deleting fails', async () => {
    const onDelete = vi.fn().mockRejectedValue(new Error('delete boom'));
    const {onClose, unmount} = mount(vi.fn().mockResolvedValue(undefined), [], onDelete);
    try {
        await act(async () => {
            deleteButton()?.click();
        });
        await flush();
        expect(onDelete).toHaveBeenCalledTimes(1);
        expect(onClose).not.toHaveBeenCalled();
        expect(document.body.textContent).toContain('delete boom');
        expect(deleteButton()?.disabled).toBe(false);
    } finally {
        unmount();
    }
});

it('deletes even when the value field holds an invalid or empty draft', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const onDelete = vi.fn().mockResolvedValue(undefined);
    const {onClose, unmount} = mount(onSave, [], onDelete);
    try {
        const input = editorInput();
        await act(async () => {
            setInputValue(input, 'a b');
        });
        await act(async () => {
            deleteButton()?.click();
        });
        await flush();
        expect(onDelete).toHaveBeenCalledTimes(1);
        expect(onSave).not.toHaveBeenCalled();
        expect(onClose).toHaveBeenCalled();
    } finally {
        unmount();
    }
});
