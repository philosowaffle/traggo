import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import moment from 'moment';
import {SnackbarProvider} from '../provider/SnackbarProvider';
import {ProfileContext, ProfileSelection} from '../provider/profile';
import {LocalizationProvider} from '@mui/x-date-pickers';
import {AdapterMoment} from '@mui/x-date-pickers/AdapterMoment';
import {TimeSpan} from './TimeSpan';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const mount = (active: ProfileSelection) => {
    const link = new ApolloLink(
        () =>
            new Observable((observer) => {
                observer.next({data: {tags: []}});
                observer.complete();
            })
    );
    const client = new ApolloClient({cache: new InMemoryCache(), link});
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    const profiles = [
        {id: 1, name: 'Work', timeSpanCount: 1},
        {id: 2, name: 'Personal', timeSpanCount: 1},
    ];
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <SnackbarProvider>
                            <LocalizationProvider dateAdapter={AdapterMoment}>
                                <ProfileContext.Provider value={{active, profiles, switchTo: () => undefined}}>
                                    <TimeSpan
                                        id={1}
                                        profileId={1}
                                        range={{from: moment('2026-12-27T10:00:00Z'), to: moment('2026-12-27T11:00:00Z')}}
                                        initialTags={[]}
                                        note=""
                                    />
                                </ProfileContext.Provider>
                            </LocalizationProvider>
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
    return {container, unmount};
};

it('hides Continue and shows a profile chip in All profiles', async () => {
    const {container, unmount} = mount('all');
    try {
        await act(async () => {
            await new Promise((resolve) => setTimeout(resolve, 0));
        });
        expect(container.querySelector('[aria-label="Continue"]')).toBeNull();
        expect(container.textContent).toContain('Work');
    } finally {
        unmount();
    }
});

it('shows Continue in a concrete profile', async () => {
    const {container, unmount} = mount(1);
    try {
        await act(async () => {
            await new Promise((resolve) => setTimeout(resolve, 0));
        });
        expect(container.querySelector('[aria-label="Continue"]')).not.toBeNull();
    } finally {
        unmount();
    }
});
