import {TagsQuery} from '../gql/__generated__';
import {Tag} from '../gql/types';
import {QueryResult} from '@apollo/client';

export interface TagInputError {
    error: string;
    value: string;
}

type SpecialTagState = 'used' | 'new' | 'no_values' | 'all_values_used';
export interface SpecialTag {
    create?: boolean;
    alreadyUsed?: boolean;
    noValues?: boolean;
    allValuesUsed?: boolean;
}

export interface TagSelectorEntry {
    tag: Omit<Tag, 'usages'> & SpecialTag;
    value: string;
}

export interface InputTag {
    key: string;
    value: string;
}

export const toInputTags = (entries: TagSelectorEntry[]): InputTag[] => {
    return entries.map((entry) => ({key: entry.tag.key, value: entry.value}));
};

export const validateTagValue = (raw: string): {value: string} | {error: string} => {
    const value = raw.trim();
    if (!value) {
        return {error: 'enter a value'};
    }
    if (/\s/.test(value)) {
        return {error: 'values cannot contain spaces'};
    }
    if (value.indexOf(':') !== -1) {
        return {error: "values cannot contain ':'"};
    }
    return {value};
};

export const replaceEntryValue = (entries: TagSelectorEntry[], index: number, value: string): TagSelectorEntry[] => {
    return entries.map((entry, i) => (i === index ? {...entry, value} : entry));
};

export const removeEntry = (entries: TagSelectorEntry[], index: number): TagSelectorEntry[] => {
    return entries.filter((_, i) => i !== index);
};

export const findDefinition = <T extends TagSelectorEntry['tag']>(tags: T[], key: string, profileId?: number): T | undefined => {
    const profileMatch =
        profileId === undefined
            ? tags.find((tag) => tag.key === key && tag.profileId !== null && tag.profileId !== undefined)
            : tags.find((tag) => tag.key === key && tag.profileId === profileId);
    if (profileMatch) {
        return profileMatch;
    }
    const globalMatch = tags.find((tag) => tag.key === key && tag.global);
    if (!globalMatch) {
        return undefined;
    }
    if (profileId === undefined) {
        return globalMatch;
    }
    const override = globalMatch.overrides.find((item) => item.profileId === profileId);
    if (override?.color) {
        return {...globalMatch, color: override.color};
    }
    return globalMatch;
};

export const toTagSelectorEntry = (
    tags: Array<TagSelectorEntry['tag']>,
    entries: InputTag[],
    profileId?: number
): TagSelectorEntry[] => {
    return entries.map((timerTag): TagSelectorEntry => {
        const definition = findDefinition(tags, timerTag.key, profileId) || specialTag(timerTag.key, 'new', profileId);
        return {
            tag: definition,
            value: timerTag.value,
        };
    });
};

export const specialTag = (name: string, state: SpecialTagState, profileId?: number): TagSelectorEntry['tag'] & {usages: 0} => {
    return {
        key: name,
        __typename: 'TagDefinition',
        color: 'gray',
        description: '',
        profileId: profileId ?? null,
        global: false,
        globalColor: null,
        hidden: false,
        overrides: [],
        create: state === 'new',
        alreadyUsed: state === 'used',
        noValues: state === 'no_values',
        allValuesUsed: state === 'all_values_used',
        usages: 0,
    };
};

const tryAdd = (tagsResult: QueryResult<TagsQuery, {}>, entry: string, onlyKeys: boolean): TagSelectorEntry | TagInputError => {
    const [keySomeCase, value, ...other] = entry.split(':');
    const key = keySomeCase.toLowerCase();

    if (other.length || !tagsResult.data || !tagsResult.data.tags) {
        return {error: `${entry} has too many colons`, value: entry};
    }

    const foundTag = tagsResult.data.tags.find((tag) => tag.key === key);

    if (foundTag === undefined) {
        return {error: `'${key}' does not exist`, value: entry};
    }

    if (onlyKeys && value) {
        return {error: `'${key}' has a value, but this field doesn't allow them`, value: entry};
    }

    if (!onlyKeys && !value) {
        return {error: `'${key}' requires a value`, value: entry};
    }

    return {tag: foundTag, value: value || ''};
};
interface EntriesAndErrors {
    errors: TagInputError[];
    entries: TagSelectorEntry[];
    usedTags: string[];
    usedPairs: string[];
}

const entryPair = (entry: TagSelectorEntry): string => `${entry.tag.key}\u0000${entry.value}`;

const groupAndCheckExistence = (onlyKeys: boolean, allowDuplicateKeys: boolean) => {
    return (a: EntriesAndErrors, entry: TagInputError | TagSelectorEntry) => {
        if ('tag' in entry) {
            if (allowDuplicateKeys) {
                const pair = entryPair(entry);
                if (a.usedPairs.indexOf(pair) === -1) {
                    a.entries = [...a.entries, entry];
                    a.usedTags = [...a.usedTags, entry.tag.key];
                    a.usedPairs = [...a.usedPairs, pair];
                } else {
                    const label = onlyKeys ? entry.tag.key : `${entry.tag.key}:${entry.value}`;
                    a.errors = [...a.errors, {value: itemLabel(entry, onlyKeys), error: `'${label}' is already defined`}];
                }
            } else if (a.usedTags.indexOf(entry.tag.key) === -1) {
                a.entries = [...a.entries, entry];
                a.usedTags = [...a.usedTags, entry.tag.key];
                a.usedPairs = [...a.usedPairs, entryPair(entry)];
            } else {
                a.errors = [...a.errors, {value: itemLabel(entry, onlyKeys), error: `'${entry.tag.key}' is already defined`}];
            }
        } else {
            a.errors = [...a.errors, entry];
        }
        return a;
    };
};

export const addValues = (
    newValue: string,
    tagsResult: QueryResult<TagsQuery, {}>,
    selectedEntries: TagSelectorEntry[],
    onlyKeys: boolean,
    allowDuplicateKeys: boolean
): EntriesAndErrors => {
    return newValue
        .split(/\s+/)
        .filter((entry) => entry)
        .map((entry) => tryAdd(tagsResult, entry, onlyKeys))
        .reduce(groupAndCheckExistence(onlyKeys, allowDuplicateKeys), {
            errors: [],
            entries: [],
            usedTags: selectedEntries.map((entry) => entry.tag.key),
            usedPairs: selectedEntries.map(entryPair),
        });
};

export const itemLabel = (tag: TagSelectorEntry, onlyShowKey = false) => {
    if (tag.tag.create) {
        return `Create tag '${tag.tag.key}'`;
    }
    if (tag.tag.alreadyUsed) {
        return `Tag '${tag.tag.key}' is already defined`;
    }
    if (tag.tag.noValues) {
        return `Unkown value '${tag.value}' of tag '${tag.tag.key}'`;
    }
    if (tag.tag.allValuesUsed) {
        return `All values of tag '${tag.tag.key}' are used`;
    }
    if (onlyShowKey) {
        return tag.tag.key;
    }
    return label(tag);
};

export const label = (tag: TagSelectorEntry) => {
    return `${tag.tag.key}:${tag.value}`;
};
