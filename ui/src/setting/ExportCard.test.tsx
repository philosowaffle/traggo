import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import moment from 'moment';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {ProfileContext} from '../provider/profile';
import {ExportCard} from './ExportCard';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const flush = async () => {
    await act(async () => {
        await new Promise((resolve) => setTimeout(resolve, 0));
    });
};

const mount = () => {
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <SnackbarProvider>
                        <ProfileContext.Provider
                            value={{
                                active: 'all',
                                profiles: [
                                    {id: 1, name: 'Work', timeSpanCount: 1},
                                    {id: 2, name: 'Personal', timeSpanCount: 1},
                                ],
                                switchTo: () => undefined,
                            }}>
                            <ExportCard />
                        </ProfileContext.Provider>
                    </SnackbarProvider>
                </ThemeProvider>
            </StyledEngineProvider>
        );
    });
    const unmount = () => {
        act(() => root.unmount());
        container.remove();
    };
    return {container, unmount};
};

it('downloads the active profile export with the profile header', async () => {
    const from = moment().startOf('month').format('YYYY-MM-DD');
    const to = moment().format('YYYY-MM-DD');
    const fetchMock = vi.fn().mockResolvedValue({
        ok: true,
        headers: new Headers({
            'Content-Disposition': `attachment; filename="traggo-timespans-${from}_${to}.csv"`,
        }),
        blob: async () => new Blob(['start,end\n']),
    });
    const originalFetch = globalThis.fetch;
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    const originalCreateObjectURL = URL.createObjectURL;
    const originalRevokeObjectURL = URL.revokeObjectURL;
    URL.createObjectURL = vi.fn(() => 'blob:export');
    URL.revokeObjectURL = vi.fn();
    const clicked: Array<{href: string; download: string}> = [];
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
        clicked.push({href: this.href, download: this.download});
    });
    const {container, unmount} = mount();
    try {
        await flush();
        expect(container.textContent).toContain('Exports the active profile (All profiles)');
        expect(container.textContent).toContain('Running timers have an empty end and duration');

        const button = Array.from(container.querySelectorAll('button')).find((b) => b.textContent === 'Download');
        expect(button).not.toBeUndefined();
        act(() => {
            button?.dispatchEvent(new MouseEvent('click', {bubbles: true}));
        });
        await flush();

        expect(fetchMock).toHaveBeenCalledWith(`export/timespans?format=csv&from=${from}&to=${to}`, {
            credentials: 'same-origin',
            headers: {'X-Traggo-Profile': 'all'},
        });
        expect(clicked).toEqual([{href: 'blob:export', download: `traggo-timespans-${from}_${to}.csv`}]);
        expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:export');
    } finally {
        unmount();
        clickSpy.mockRestore();
        globalThis.fetch = originalFetch;
        URL.createObjectURL = originalCreateObjectURL;
        URL.revokeObjectURL = originalRevokeObjectURL;
    }
});
