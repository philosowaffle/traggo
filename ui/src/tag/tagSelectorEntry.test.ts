import {
    addValues,
    findDefinition,
    removeEntry,
    replaceEntryValue,
    TagSelectorEntry,
    toTagSelectorEntry,
    validateTagValue,
} from './tagSelectorEntry';
import {QueryResult} from '@apollo/client';
import {TagsQuery} from '../gql/__generated__';

const tag = (key: string): TagSelectorEntry['tag'] => ({
    __typename: 'TagDefinition',
    key,
    color: 'red',
    description: '',
    profileId: 1,
    global: false,
    globalColor: null,
    hidden: false,
    overrides: [],
});

const entries = (): TagSelectorEntry[] => [
    {tag: tag('a'), value: '1'},
    {tag: tag('b'), value: '2'},
    {tag: tag('c'), value: '3'},
];

describe('findDefinition', () => {
    const globalTag = (key: string, color: string, overrides: TagSelectorEntry['tag']['overrides'] = []) => ({
        __typename: 'TagDefinition' as const,
        key,
        color,
        description: '',
        profileId: null,
        global: true,
        globalColor: color,
        hidden: false,
        overrides,
    });

    it('prefers a profile match over a global tag', () => {
        const tags = [globalTag('shared', '#111'), {...tag('shared'), color: 'red'}];
        expect(findDefinition(tags, 'shared', 1)?.color).toBe('red');
    });

    it('falls back to the global tag and applies the profile override color', () => {
        const tags = [
            globalTag('shared', '#111', [{profileId: 2, color: '#222', hidden: false, __typename: 'TagProfileOverride'}]),
        ];
        expect(findDefinition(tags, 'shared', 1)?.color).toBe('#111');
        expect(findDefinition(tags, 'shared', 2)?.color).toBe('#222');
        expect(findDefinition(tags, 'missing', 1)).toBeUndefined();
    });

    it('uses the global color without an active profile', () => {
        const tags = [globalTag('shared', '#111')];
        const selectorEntries = toTagSelectorEntry(tags, [{key: 'shared', value: 'v'}]);
        expect(selectorEntries[0].tag.global).toBe(true);
        expect(selectorEntries[0].tag.color).toBe('#111');
    });
});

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

const tagsResult = (keys: string[]): QueryResult<TagsQuery, {}> =>
    ({
        data: {
            tags: keys.map((key) => ({
                __typename: 'TagDefinition',
                key,
                color: 'red',
                description: '',
                profileId: 1,
                usages: 0,
                global: false,
                globalColor: null,
                hidden: false,
                overrides: [],
            })),
        },
    }) as unknown as QueryResult<TagsQuery, {}>;

const selected = (key: string, value: string): TagSelectorEntry => ({tag: tag(key), value});

describe('addValues with duplicate keys allowed', () => {
    const result = tagsResult(['pet']);

    it('accepts a second distinct value for the same key', () => {
        const added = addValues('pet:b ', result, [selected('pet', 'a')], false, true);
        expect(added.errors).toEqual([]);
        expect(added.entries.map((entry) => `${entry.tag.key}:${entry.value}`)).toEqual(['pet:b']);
        expect(added.usedTags).toEqual(['pet', 'pet']);
    });

    it('accepts distinct values for the same key in one paste', () => {
        const added = addValues('pet:a pet:b ', result, [], false, true);
        expect(added.errors).toEqual([]);
        expect(added.entries.map((entry) => `${entry.tag.key}:${entry.value}`)).toEqual(['pet:a', 'pet:b']);
    });

    it('rejects an exact duplicate already selected', () => {
        const added = addValues('pet:a ', result, [selected('pet', 'a')], false, true);
        expect(added.entries).toEqual([]);
        expect(added.errors).toEqual([{value: 'pet:a', error: "'pet:a' is already defined"}]);
    });

    it('rejects an exact duplicate within one paste', () => {
        const added = addValues('pet:a pet:a ', result, [], false, true);
        expect(added.entries.map((entry) => `${entry.tag.key}:${entry.value}`)).toEqual(['pet:a']);
        expect(added.errors).toEqual([{value: 'pet:a', error: "'pet:a' is already defined"}]);
    });

    it('keeps key-level rejection when duplicate keys are not allowed', () => {
        const added = addValues('pet:b ', result, [selected('pet', 'a')], false, false);
        expect(added.entries).toEqual([]);
        expect(added.errors).toEqual([{value: 'pet:b', error: "'pet' is already defined"}]);
    });
});
