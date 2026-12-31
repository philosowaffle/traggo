import {
    DATE_COLUMN,
    effectiveSort,
    Indexed,
    LABEL_COLUMN,
    nextSort,
    sortHorizontalKeys,
    sortVerticalRows,
    TOTAL_KEY,
} from './tableSort';

const row = (start: string, data: Record<string, number>): Indexed => ({start, end: start, data});

describe('nextSort', () => {
    it('starts a new horizontal column ascending', () => {
        expect(nextSort(null, 'horizontal', '2026-01-01T00:00:00Z')).toEqual({
            mode: 'horizontal',
            column: '2026-01-01T00:00:00Z',
            direction: 'asc',
        });
    });

    it('toggles the active column direction', () => {
        const first = nextSort(null, 'horizontal', LABEL_COLUMN);
        expect(first.direction).toBe('asc');
        const second = nextSort(first, 'horizontal', LABEL_COLUMN);
        expect(second.direction).toBe('desc');
        const third = nextSort(second, 'horizontal', LABEL_COLUMN);
        expect(third.direction).toBe('asc');
    });

    it('starts a different column ascending', () => {
        const current = {mode: 'horizontal' as const, column: LABEL_COLUMN, direction: 'desc' as const};
        expect(nextSort(current, 'horizontal', '2026-01-01T00:00:00Z').direction).toBe('asc');
    });

    it('starts Vertical Date descending because Date asc is the default active sort', () => {
        expect(nextSort(null, 'vertical', DATE_COLUMN)).toEqual({mode: 'vertical', column: DATE_COLUMN, direction: 'desc'});
        expect(nextSort(null, 'vertical', 'proj:a')).toEqual({mode: 'vertical', column: 'proj:a', direction: 'asc'});
    });
});

describe('sortVerticalRows', () => {
    const rows = [
        row('2026-01-03T00:00:00Z', {'proj:a': 36000, 'proj:b': 100}),
        row('2026-01-01T00:00:00Z', {'proj:a': 32400, 'proj:b': 9000}),
        row('2026-01-02T00:00:00Z', {'proj:a': 36000}),
    ];

    it('defaults to date ascending', () => {
        expect(sortVerticalRows(rows, null).map((r) => r.start)).toEqual([
            '2026-01-01T00:00:00Z',
            '2026-01-02T00:00:00Z',
            '2026-01-03T00:00:00Z',
        ]);
    });

    it('sorts by Date ascending and descending', () => {
        const desc = sortVerticalRows(rows, {mode: 'vertical', column: DATE_COLUMN, direction: 'desc'});
        expect(desc.map((r) => r.start)).toEqual(['2026-01-03T00:00:00Z', '2026-01-02T00:00:00Z', '2026-01-01T00:00:00Z']);
    });

    it('sorts a tag column numerically (9h before 10h) and keeps ties stable', () => {
        const asc = sortVerticalRows(rows, {mode: 'vertical', column: 'proj:a', direction: 'asc'});
        expect(asc.map((r) => r.start)).toEqual(['2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z']);
        const desc = sortVerticalRows(rows, {mode: 'vertical', column: 'proj:a', direction: 'desc'});
        // Ties keep the default date-ascending order rather than reversing it.
        expect(desc.map((r) => r.start)).toEqual(['2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z', '2026-01-01T00:00:00Z']);
    });

    it('treats a missing key as 0', () => {
        const sorted = sortVerticalRows(rows, {mode: 'vertical', column: 'proj:b', direction: 'asc'});
        expect(sorted.map((r) => r.start)).toEqual(['2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z', '2026-01-01T00:00:00Z']);
    });

    it('sorts the Total column like any other duration column', () => {
        const withTotal = rows.map((r) => ({
            ...r,
            data: {...r.data, Total: Object.values(r.data).reduce((sum, value) => sum + value, 0)},
        }));
        expect(
            sortVerticalRows(withTotal, {mode: 'vertical', column: TOTAL_KEY, direction: 'desc'}).map((r) => r.data.Total)
        ).toEqual([41400, 36100, 36000]);
    });

    it('falls back to date ascending for an unknown column or another mode', () => {
        const unknown = sortVerticalRows(rows, {mode: 'vertical', column: 'nope', direction: 'desc'});
        expect(unknown.map((r) => r.start)).toEqual(['2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z']);
        const otherMode = sortVerticalRows(rows, {mode: 'horizontal', column: 'proj:a', direction: 'desc'});
        expect(otherMode.map((r) => r.start)).toEqual(['2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z']);
    });

    it('does not mutate the input array', () => {
        const copy = [...rows];
        sortVerticalRows(rows, {mode: 'vertical', column: 'proj:a', direction: 'asc'});
        expect(rows).toEqual(copy);
    });
});

describe('sortHorizontalKeys', () => {
    const rows = [
        row('2026-01-01T00:00:00Z', {'proj:a': 32400, 'proj:b': 36000}),
        row('2026-01-02T00:00:00Z', {'proj:a': 36000, 'proj:b': 32400}),
    ];
    const keys = ['proj:b', 'proj:a', TOTAL_KEY];

    it('sorts labels alphabetically ascending and descending', () => {
        expect(sortHorizontalKeys(keys, rows, {mode: 'horizontal', column: LABEL_COLUMN, direction: 'asc'})).toEqual([
            'proj:a',
            'proj:b',
            TOTAL_KEY,
        ]);
        expect(sortHorizontalKeys(keys, rows, {mode: 'horizontal', column: LABEL_COLUMN, direction: 'desc'})).toEqual([
            'proj:b',
            'proj:a',
            TOTAL_KEY,
        ]);
    });

    it('sorts by a date column duration and keeps Total last in both directions', () => {
        const ascending = sortHorizontalKeys(keys, rows, {
            mode: 'horizontal',
            column: '2026-01-01T00:00:00Z',
            direction: 'asc',
        });
        expect(ascending).toEqual(['proj:a', 'proj:b', TOTAL_KEY]);
        const descending = sortHorizontalKeys(keys, rows, {
            mode: 'horizontal',
            column: '2026-01-01T00:00:00Z',
            direction: 'desc',
        });
        expect(descending).toEqual(['proj:b', 'proj:a', TOTAL_KEY]);
    });

    it('treats a missing key as 0', () => {
        const sparseRows = [row('2026-01-01T00:00:00Z', {'proj:a': 100})];
        expect(
            sortHorizontalKeys(['proj:a', 'proj:b'], sparseRows, {
                mode: 'horizontal',
                column: '2026-01-01T00:00:00Z',
                direction: 'asc',
            })
        ).toEqual(['proj:b', 'proj:a']);
    });

    it('leaves the order unchanged for an invalid sort or another mode', () => {
        expect(sortHorizontalKeys(keys, rows, {mode: 'horizontal', column: 'missing-start', direction: 'desc'})).toEqual(keys);
        expect(sortHorizontalKeys(keys, rows, {mode: 'vertical', column: LABEL_COLUMN, direction: 'desc'})).toEqual(keys);
        expect(sortHorizontalKeys(keys, rows, null)).toEqual(keys);
    });

    it('does not mutate the input array', () => {
        const copy = [...keys];
        sortHorizontalKeys(keys, rows, {mode: 'horizontal', column: LABEL_COLUMN, direction: 'asc'});
        expect(keys).toEqual(copy);
    });
});

describe('effectiveSort', () => {
    it('shows Date ascending for a vertical table with no sort', () => {
        expect(effectiveSort('vertical', null, ['proj:a'])).toEqual({column: DATE_COLUMN, direction: 'asc'});
    });

    it('shows no active column for a horizontal table with no sort', () => {
        expect(effectiveSort('horizontal', null, ['2026-01-01T00:00:00Z'])).toBeNull();
    });

    it('returns the active sort when its column exists in the same mode', () => {
        const sort = {mode: 'vertical' as const, column: 'proj:a', direction: 'desc' as const};
        expect(effectiveSort('vertical', sort, ['proj:a'])).toEqual({column: 'proj:a', direction: 'desc'});
    });

    it('ignores a sort whose column disappeared or belongs to the other mode', () => {
        expect(effectiveSort('vertical', {mode: 'vertical', column: 'gone', direction: 'desc'}, ['proj:a'])).toEqual({
            column: DATE_COLUMN,
            direction: 'asc',
        });
        expect(
            effectiveSort('horizontal', {mode: 'vertical', column: LABEL_COLUMN, direction: 'desc'}, ['2026-01-01T00:00:00Z'])
        ).toBeNull();
    });
});
