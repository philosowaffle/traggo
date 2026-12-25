import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {EditGlass} from './EditGlass';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

it('only marks the drag region as the grid drag handle', async () => {
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);

    await act(async () => {
        root.render(<EditGlass doEdit={() => {}} doDelete={() => {}} />);
    });

    const handles = container.querySelectorAll('.dashboard-drag-handle');
    expect(handles).toHaveLength(1);
    expect(handles[0].textContent).toContain('drag here');

    const clickable = [...container.querySelectorAll<HTMLElement>('div')].filter((el) => el.style.cursor === 'pointer');
    expect(clickable.length).toBeGreaterThan(0);
    for (const el of clickable) {
        expect(handles[0].contains(el)).toBe(false);
    }

    await act(async () => {
        root.unmount();
    });
    container.remove();
});
