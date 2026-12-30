import {QuickAddSpan, tagSetKey, topTagSets} from './quickadd';

const span = (start: string, tags: QuickAddSpan['tags'] = []): QuickAddSpan => ({start, tags});

const known = new Set(['project', 'type', 'a', 'b']);

describe('tagSetKey', () => {
    it('dedupes exact pairs, sorts by key and value, and joins canonically', () => {
        const key = tagSetKey([
            {key: 'b', value: '2'},
            {key: 'a', value: '2'},
            {key: 'a', value: '1'},
            {key: 'a', value: '1'},
        ]);
        expect(key).toBe('a\u00001\u0001a\u00002\u0001b\u00002');
        expect(tagSetKey([])).toBe('');
    });
});

describe('topTagSets', () => {
    it('groups the same tag set in a different tag order as one entry', () => {
        const sets = topTagSets(
            [
                span('2026-12-25T10:00:00', [
                    {key: 'project', value: 'traggo'},
                    {key: 'type', value: 'dev'},
                ]),
                span('2026-12-25T11:00:00', [
                    {key: 'type', value: 'dev'},
                    {key: 'project', value: 'traggo'},
                ]),
            ],
            known
        );

        expect(sets).toHaveLength(1);
        expect(sets[0].count).toBe(2);
        expect(sets[0].tags).toEqual([
            {key: 'project', value: 'traggo'},
            {key: 'type', value: 'dev'},
        ]);
        expect(sets[0].label).toBe('project:traggo type:dev');
    });

    it('ranks by count first and breaks ties by most recent use', () => {
        const sets = topTagSets(
            [
                span('2026-12-25T10:00:00', [{key: 'a', value: '1'}]),
                span('2026-12-25T09:00:00', [{key: 'b', value: '2'}]),
                span('2026-12-25T08:00:00', [{key: 'a', value: '1'}]),
                span('2026-12-25T12:00:00', [{key: 'project', value: 'traggo'}]),
            ],
            known
        );

        expect(sets.map((set) => set.label)).toEqual(['a:1', 'project:traggo', 'b:2']);
    });

    it('returns no more than the limit', () => {
        const spans = ['a:1', 'a:2', 'a:3', 'a:4', 'a:5', 'a:6'].map((entry, index) =>
            span(`2026-12-25T1${index}:00:00`, [{key: entry.split(':')[0], value: entry.split(':')[1]}])
        );

        const sets = topTagSets(spans, known, 3);
        expect(sets).toHaveLength(3);
        expect(topTagSets(spans, known)).toHaveLength(5);
    });

    it('ignores spans with no tags and returns an empty list when none remain', () => {
        expect(
            topTagSets(
                [span('2026-12-25T10:00:00', []), span('2026-12-25T11:00:00', null), span('2026-12-25T12:00:00', undefined)],
                known
            )
        ).toEqual([]);
    });

    it('keeps distinct values for the same key and collapses exact duplicates within a span', () => {
        const sets = topTagSets(
            [
                span('2026-12-25T10:00:00', [
                    {key: 'a', value: '1'},
                    {key: 'a', value: '2'},
                    {key: 'a', value: '1'},
                    {key: 'b', value: '3'},
                ]),
                span('2026-12-25T11:00:00', [
                    {key: 'b', value: '3'},
                    {key: 'a', value: '1'},
                    {key: 'a', value: '2'},
                ]),
            ],
            known
        );

        expect(sets).toHaveLength(1);
        expect(sets[0].count).toBe(2);
        expect(sets[0].label).toBe('a:1 a:2 b:3');
        expect(sets[0].tags).toEqual([
            {key: 'a', value: '1'},
            {key: 'a', value: '2'},
            {key: 'b', value: '3'},
        ]);
    });

    it('skips spans referencing an unknown tag key without affecting other sets', () => {
        const sets = topTagSets(
            [
                span('2026-12-25T10:00:00', [
                    {key: 'a', value: '1'},
                    {key: 'deleted', value: 'x'},
                ]),
                span('2026-12-25T11:00:00', [{key: 'b', value: '2'}]),
            ],
            known
        );

        expect(sets.map((set) => set.label)).toEqual(['b:2']);
    });

    it('compares values case-sensitively', () => {
        const sets = topTagSets(
            [span('2026-12-25T10:00:00', [{key: 'a', value: 'X'}]), span('2026-12-25T11:00:00', [{key: 'a', value: 'x'}])],
            known
        );

        expect(sets.map((set) => set.label)).toEqual(['a:x', 'a:X']);
    });

    it('sorts tags and labels deterministically and breaks full ties by canonical key', () => {
        const sets = topTagSets(
            [
                span('2026-12-25T10:00:00', [
                    {key: 'b', value: '2'},
                    {key: 'a', value: '1'},
                ]),
                span('2026-12-25T10:00:00', [{key: 'a', value: '2'}]),
            ],
            known
        );

        expect(sets.map((set) => set.label)).toEqual(['a:1 b:2', 'a:2']);
        expect(sets[0].tags).toEqual([
            {key: 'a', value: '1'},
            {key: 'b', value: '2'},
        ]);
    });
});
