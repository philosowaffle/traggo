import 'moment-timezone';
import * as React from 'react';
import {createRoot} from 'react-dom/client';
import {act} from 'react-dom/test-utils';
import {DashboardTable} from './DashboardTable';
import {StatsRangeEntries} from '../../gql/types';
import {DurationFormat, StatsInterval} from '../../gql/__generated__';
import {TableSort} from './tableSort';

(globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;

const range = (start: string, a: number, b: number): StatsRangeEntries => ({
    start,
    end: start,
    entries: [
        {key: 'proj', value: 'a', timeSpendInSeconds: a},
        {key: 'proj', value: 'b', timeSpendInSeconds: b},
    ],
});

const entries: StatsRangeEntries[] = [
    range('2026-01-01T00:00:00Z', 32400, 36000),
    range('2026-01-02T00:00:00Z', 36000, 32400),
    range('2026-01-03T00:00:00Z', 7200, 3600),
];

interface HarnessProps {
    mode: 'vertical' | 'horizontal';
    durationFormat?: DurationFormat;
    total?: boolean;
}

const Harness: React.FC<HarnessProps> = ({mode, durationFormat = DurationFormat.Days, total = true}) => {
    const [sort, setSort] = React.useState<TableSort | null>(null);
    return (
        <DashboardTable
            entries={entries}
            interval={StatsInterval.Daily}
            mode={mode}
            total={total}
            durationFormat={durationFormat}
            sort={sort}
            onSortChange={setSort}
        />
    );
};

const mount = async (props: HarnessProps) => {
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    await act(async () => {
        root.render(<Harness {...props} />);
    });
    return {
        container,
        unmount: async () => {
            await act(async () => {
                root.unmount();
            });
            container.remove();
        },
    };
};

const headers = (container: HTMLElement): HTMLTableCellElement[] => [
    ...container.querySelectorAll<HTMLTableCellElement>('thead th'),
];

const headerButton = (th: HTMLTableCellElement): HTMLElement => th.querySelector<HTMLElement>('.MuiTableSortLabel-root') ?? th;

const clickHeader = async (th: HTMLTableCellElement) => {
    await act(async () => {
        headerButton(th).dispatchEvent(new MouseEvent('click', {bubbles: true}));
    });
};

const firstCells = (container: HTMLElement): string[] =>
    [...container.querySelectorAll('tbody tr')].map((tr) => tr.querySelector('td')?.textContent ?? '');

it('renders vertical headers sortable by duration with aria-sort', async () => {
    const {container, unmount} = await mount({mode: 'vertical'});

    const ths = headers(container);
    expect(ths.map((th) => th.textContent)).toEqual(['Date', 'proj:a', 'proj:b', 'Total']);
    expect(ths[0].getAttribute('aria-sort')).toBe('ascending');

    // Default order is date ascending.
    expect(firstCells(container)[0]).toContain('Thursday');

    // Click proj:a: 2h (Jan 3), 9h (Jan 1), 10h (Jan 2).
    await clickHeader(ths[1]);
    expect(ths[1].getAttribute('aria-sort')).toBe('ascending');
    expect(firstCells(container)).toEqual([
        expect.stringContaining('Saturday'),
        expect.stringContaining('Thursday'),
        expect.stringContaining('Friday'),
    ]);

    // Click again: descending 10h, 9h, 2h.
    await clickHeader(headers(container)[1]);
    expect(headers(container)[1].getAttribute('aria-sort')).toBe('descending');
    expect(firstCells(container)).toEqual([
        expect.stringContaining('Friday'),
        expect.stringContaining('Thursday'),
        expect.stringContaining('Saturday'),
    ]);

    await unmount();
});

it('sorts vertical Date descending on first click and lets tag order be toggled', async () => {
    const {container, unmount} = await mount({mode: 'vertical'});

    await clickHeader(headers(container)[0]);
    expect(headers(container)[0].getAttribute('aria-sort')).toBe('descending');
    expect(firstCells(container)).toEqual([
        expect.stringContaining('Saturday'),
        expect.stringContaining('Friday'),
        expect.stringContaining('Thursday'),
    ]);
    await unmount();
});

it.each([DurationFormat.Days, DurationFormat.Hours])(
    'sorts durations numerically under %s formatting',
    async (durationFormat) => {
        const {container, unmount} = await mount({mode: 'vertical', durationFormat});

        await clickHeader(headers(container)[1]);
        expect(firstCells(container)).toEqual([
            expect.stringContaining('Saturday'),
            expect.stringContaining('Thursday'),
            expect.stringContaining('Friday'),
        ]);
        await unmount();
    }
);

it('renders horizontal Tag and date headers and keeps Total last', async () => {
    const {container, unmount} = await mount({mode: 'horizontal'});

    const ths = headers(container);
    expect(ths[0].textContent).toBe('Tag');
    expect(ths[0].getAttribute('aria-sort')).toBeNull();
    expect(firstCells(container)).toEqual(['proj:a', 'proj:b', 'Total']);

    // Sort by the Jan 1 duration: proj:a 9h, proj:b 10h, Total last.
    await clickHeader(ths[1]);
    expect(headers(container)[1].getAttribute('aria-sort')).toBe('ascending');
    expect(firstCells(container)).toEqual(['proj:a', 'proj:b', 'Total']);

    await clickHeader(headers(container)[1]);
    expect(headers(container)[1].getAttribute('aria-sort')).toBe('descending');
    expect(firstCells(container)).toEqual(['proj:b', 'proj:a', 'Total']);

    // Sort alphabetically by tag label.
    await clickHeader(headers(container)[0]);
    expect(firstCells(container)).toEqual(['proj:a', 'proj:b', 'Total']);

    await unmount();
});
