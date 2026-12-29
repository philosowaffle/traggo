import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {TagColorField} from './TagColorField';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const setInputValue = (input: HTMLInputElement, value: string) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
    if (!setter) {
        throw new Error('no native input value setter');
    }
    setter.call(input, value);
    input.dispatchEvent(new Event('input', {bubbles: true}));
};

const Harness: React.FC<{initial: string}> = ({initial}) => {
    const [value, setValue] = React.useState(initial);
    return (
        <div>
            <TagColorField value={value} onChange={setValue} />
            <span data-testid="value">{value}</span>
        </div>
    );
};

const mount = (initial: string) => {
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(<Harness initial={initial} />);
    });
    const input = container.querySelector<HTMLInputElement>('input[aria-label="Hex color"]');
    if (!input) {
        throw new Error('hex input not found');
    }
    return {
        container,
        input,
        value: () => container.querySelector('[data-testid="value"]')?.textContent,
        unmount: () => {
            act(() => root.unmount());
            container.remove();
        },
    };
};

it('updates the value for a valid typed hex color', async () => {
    const {input, value, unmount} = mount('#e6b3b3');
    try {
        await act(async () => {
            setInputValue(input, '#1A2B3C');
        });
        expect(value()).toBe('#1A2B3C');
        expect(input.value).toBe('#1A2B3C');
    } finally {
        unmount();
    }
});

it('shows an inline error for an invalid hex color', async () => {
    const {container, input, unmount} = mount('#e6b3b3');
    try {
        await act(async () => {
            setInputValue(input, 'red');
        });
        expect(container.textContent).toContain('Use a hex color like #1a2b3c');
    } finally {
        unmount();
    }
});

it('keeps the exact text while extending a short valid hex', async () => {
    const {input, value, unmount} = mount('#e6b3b3');
    try {
        await act(async () => {
            setInputValue(input, '#abc');
        });
        expect(input.value).toBe('#abc');
        await act(async () => {
            setInputValue(input, '#abcdef');
        });
        expect(input.value).toBe('#abcdef');
        expect(value()).toBe('#abcdef');
    } finally {
        unmount();
    }
});
