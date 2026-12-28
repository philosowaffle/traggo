import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {DialogCancelButton, DialogConfirmButton} from './DialogButtons';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const render = (element: React.ReactElement) => {
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(element);
    });
    const button = container.querySelector<HTMLButtonElement>('button');
    if (!button) {
        throw new Error('button not found');
    }
    return {
        button,
        unmount: () => {
            act(() => root.unmount());
            container.remove();
        },
    };
};

it('renders the confirm action as a contained primary button', () => {
    const {button, unmount} = render(<DialogConfirmButton>Create</DialogConfirmButton>);
    try {
        expect(button.classList.contains('MuiButton-contained')).toBe(true);
        expect(button.classList.contains('MuiButton-containedPrimary')).toBe(true);
    } finally {
        unmount();
    }
});

it('renders a destructive confirm action as a contained error button', () => {
    const {button, unmount} = render(<DialogConfirmButton destructive>Delete</DialogConfirmButton>);
    try {
        expect(button.classList.contains('MuiButton-contained')).toBe(true);
        expect(button.classList.contains('MuiButton-containedError')).toBe(true);
    } finally {
        unmount();
    }
});

it('renders the cancel action as an outlined button', () => {
    const {button, unmount} = render(<DialogCancelButton>Cancel</DialogCancelButton>);
    try {
        expect(button.classList.contains('MuiButton-outlined')).toBe(true);
        expect(button.classList.contains('MuiButton-outlinedPrimary')).toBe(true);
    } finally {
        unmount();
    }
});

it('keeps the disabled state on the confirm action', () => {
    const {button, unmount} = render(<DialogConfirmButton disabled>Create</DialogConfirmButton>);
    try {
        expect(button.disabled).toBe(true);
        expect(button.classList.contains('Mui-disabled')).toBe(true);
    } finally {
        unmount();
    }
});
