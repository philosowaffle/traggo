import {toCustomItems, visibleCustomItems} from './customQuickAdd';

describe('customQuickAdd', () => {
    const known = new Set(['project', 'client']);

    it('keeps input order and builds label and missing keys', () => {
        const items = toCustomItems(
            [
                {id: 2, name: 'First', tags: [{key: 'project', value: 'traggo'}]},
                {
                    id: 1,
                    name: 'Second',
                    tags: [
                        {key: 'client', value: 'acme'},
                        {key: 'gone', value: 'x'},
                        {key: 'gone', value: 'y'},
                        {key: 'project', value: 'other'},
                    ],
                },
            ],
            known
        );
        expect(items.map((item) => item.id)).toEqual([2, 1]);
        expect(items[0]).toMatchObject({name: 'First', tagLabel: 'project:traggo', missingKeys: []});
        expect(items[1].tagLabel).toBe('client:acme gone:x gone:y project:other');
        expect(items[1].missingKeys).toEqual(['gone']);
        expect(items[1].tags).toEqual([
            {key: 'client', value: 'acme'},
            {key: 'gone', value: 'x'},
            {key: 'gone', value: 'y'},
            {key: 'project', value: 'other'},
        ]);
    });

    it('reports multiple distinct missing keys in tag order', () => {
        const items = toCustomItems(
            [
                {
                    id: 1,
                    name: 'Stale',
                    tags: [
                        {key: 'z', value: '1'},
                        {key: 'a', value: '2'},
                        {key: 'z', value: '3'},
                    ],
                },
            ],
            known
        );
        expect(items[0].missingKeys).toEqual(['z', 'a']);
    });

    it('visibleCustomItems hides stale items and keeps order', () => {
        const items = toCustomItems(
            [
                {id: 1, name: 'Valid', tags: [{key: 'project', value: 'a'}]},
                {id: 2, name: 'Stale', tags: [{key: 'gone', value: 'x'}]},
                {id: 3, name: 'Also valid', tags: [{key: 'client', value: 'acme'}]},
            ],
            known
        );
        expect(visibleCustomItems(items).map((item) => item.id)).toEqual([1, 3]);
    });
});
