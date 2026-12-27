import {removeEntry, replaceEntryValue, TagSelectorEntry, validateTagValue} from './tagSelectorEntry';

const tag = (key: string): TagSelectorEntry['tag'] => ({
    __typename: 'TagDefinition',
    key,
    color: 'red',
    description: '',
    profileId: 1,
});

const entries = (): TagSelectorEntry[] => [
    {tag: tag('a'), value: '1'},
    {tag: tag('b'), value: '2'},
    {tag: tag('c'), value: '3'},
];

describe('validateTagValue', () => {
    it.each([
        {raw: '', expected: {error: 'enter a value'}},
        {raw: '   ', expected: {error: 'enter a value'}},
        {raw: 'a b', expected: {error: 'values cannot contain spaces'}},
        {raw: ' a\tb ', expected: {error: 'values cannot contain spaces'}},
        {raw: 'a:b', expected: {error: "values cannot contain ':'"}},
        {raw: '  value  ', expected: {value: 'value'}},
        {raw: 'value', expected: {value: 'value'}},
    ])('$raw -> $expected', ({raw, expected}) => {
        expect(validateTagValue(raw)).toEqual(expected);
    });
});

describe('replaceEntryValue', () => {
    it.each([
        {name: 'first', index: 0, value: '9'},
        {name: 'middle', index: 1, value: '9'},
        {name: 'last', index: 2, value: '9'},
    ])('replaces only the value at the $name index and keeps order', ({index, value}) => {
        const original = entries();
        const updated = replaceEntryValue(original, index, value);

        expect(updated).toHaveLength(3);
        expect(updated.map((entry) => entry.tag.key)).toEqual(['a', 'b', 'c']);
        updated.forEach((entry, i) => {
            if (i === index) {
                expect(entry.value).toBe(value);
                expect(entry.tag).toBe(original[i].tag);
            } else {
                expect(entry).toBe(original[i]);
            }
        });
        expect(original[index].value).toBe(String(index + 1));
    });
});

describe('removeEntry', () => {
    it.each([
        {name: 'first', index: 0, emitted: [1, 2]},
        {name: 'middle', index: 1, emitted: [0, 2]},
        {name: 'last', index: 2, emitted: [0, 1]},
    ])('removes only the entry at the $name index and keeps order', ({index, emitted}) => {
        const original = entries();
        const updated = removeEntry(original, index);

        expect(updated).toHaveLength(2);
        expect(updated).toEqual(emitted.map((i) => original[i]));
        updated.forEach((entry, i) => {
            expect(entry).toBe(original[emitted[i]]);
        });
        expect(original).toHaveLength(3);
        expect(original.map((entry) => entry.tag.key)).toEqual(['a', 'b', 'c']);
    });

    it('returns an empty list when the only entry is removed', () => {
        const original = entries().slice(0, 1);
        expect(removeEntry(original, 0)).toEqual([]);
        expect(original).toHaveLength(1);
    });
});
