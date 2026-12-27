import {replaceEntryValue, TagSelectorEntry, validateTagValue} from './tagSelectorEntry';

const tag = (key: string): TagSelectorEntry['tag'] => ({
    __typename: 'TagDefinition',
    key,
    color: 'red',
    description: '',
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
