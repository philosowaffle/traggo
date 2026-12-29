import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {ApolloClient, ApolloLink, ApolloProvider, InMemoryCache, Observable} from '@apollo/client';
import {createTheme, StyledEngineProvider, ThemeProvider} from '@mui/material/styles';
import Paper from '@mui/material/Paper';
import {DashboardEntryForm} from './DashboardEntryForm';
import {DashboardItem} from '../../gql/types';
import {EntryType, StatsInterval} from '../../gql/__generated__';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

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

const makeEntry = (): DashboardItem =>
    ({
        id: 1,
        title: 'Test',
        entryType: EntryType.BarChart,
        total: false,
        statsSelection: {
            tags: [],
            interval: StatsInterval.Daily,
            range: null,
            rangeId: 1,
            excludeTags: [],
            includeTags: [],
        },
    }) as unknown as DashboardItem;

const mount = () => {
    const tags = ['a', 'b'].map((key) => ({
        __typename: 'TagDefinition',
        key,
        color: 'red',
        description: '',
        usages: 0,
        profileId: 1,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
    }));
    const client = new ApolloClient({
        cache: new InMemoryCache(),
        link: new ApolloLink(
            (operation) =>
                new Observable((observer) => {
                    if (operation.operationName === 'Tags') {
                        observer.next({data: {tags}});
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
    const entry = makeEntry();
    act(() => {
        root.render(
            <StyledEngineProvider injectFirst>
                <ThemeProvider theme={createTheme()}>
                    <ApolloProvider client={client}>
                        <Paper data-testid="dashboard-popup">
                            <DashboardEntryForm entry={entry} onChange={() => undefined} ranges={{1: 'This week'}} />
                        </Paper>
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
    };
    return {unmount};
};

it('renders all three tag fields as outlined fields with labels', async () => {
    const {unmount} = mount();
    try {
        await flush();
        const tagInputs = document.body.querySelectorAll<HTMLInputElement>('input[placeholder="Enter Tags"]');
        expect(tagInputs).toHaveLength(3);
        tagInputs.forEach((input) => expect(input.closest('.MuiOutlinedInput-root')).not.toBeNull());
        const labels = Array.from(document.body.querySelectorAll('label')).map((label) => label.textContent);
        expect(labels.some((text) => text?.includes('Tags'))).toBe(true);
        expect(labels.some((text) => text?.includes('Exclude'))).toBe(true);
        expect(labels.some((text) => text?.includes('Include'))).toBe(true);
    } finally {
        unmount();
    }
});

it('portals tag suggestions outside the dashboard popup', async () => {
    const {unmount} = mount();
    try {
        await flush();
        const input = document.body.querySelector<HTMLInputElement>('input[placeholder="Enter Tags"]');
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
        expect(list?.closest('[data-testid="dashboard-popup"]')).toBeNull();
        expect(document.body.contains(list)).toBe(true);
    } finally {
        unmount();
    }
});
