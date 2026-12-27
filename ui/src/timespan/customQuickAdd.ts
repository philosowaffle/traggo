import {InputTag} from '../tag/tagSelectorEntry';

export interface CustomQuickAddItem {
    id: number;
    name: string;
    tags: InputTag[];
    tagLabel: string;
    missingKeys: string[];
}

export interface QuickAddTagSetLike {
    id: number;
    name: string;
    tags: ReadonlyArray<{key: string; value: string}>;
}

export const toCustomItems = (sets: ReadonlyArray<QuickAddTagSetLike>, knownKeys: ReadonlySet<string>): CustomQuickAddItem[] => {
    return sets.map((set) => {
        const tags = set.tags.map((tag) => ({key: tag.key, value: tag.value}));
        const missingKeys: string[] = [];
        for (const tag of tags) {
            if (!knownKeys.has(tag.key) && missingKeys.indexOf(tag.key) === -1) {
                missingKeys.push(tag.key);
            }
        }
        return {
            id: set.id,
            name: set.name,
            tags,
            tagLabel: tags.map((tag) => `${tag.key}:${tag.value}`).join(' '),
            missingKeys,
        };
    });
};

export const visibleCustomItems = (items: CustomQuickAddItem[]): CustomQuickAddItem[] => {
    return items.filter((item) => item.missingKeys.length === 0);
};
