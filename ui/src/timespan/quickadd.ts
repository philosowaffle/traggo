import moment from 'moment';
import {InputTag} from '../tag/tagSelectorEntry';

export const QUICK_ADD_WINDOW = 100;
export const QUICK_ADD_LIMIT = 5;

export interface QuickAddSpan {
    start: string;
    tags?: Array<{key: string; value: string}> | null;
}

export interface QuickAddSet {
    tags: InputTag[];
    label: string;
    key: string;
    count: number;
}

const compareStrings = (a: string, b: string) => {
    if (a < b) {
        return -1;
    }
    if (a > b) {
        return 1;
    }
    return 0;
};

export const canonicalTags = (tags: ReadonlyArray<{key: string; value: string}>): InputTag[] => {
    const seen = new Set<string>();
    const deduped: InputTag[] = [];
    for (const tag of tags) {
        const pair = tag.key + '\u0000' + tag.value;
        if (seen.has(pair)) {
            continue;
        }
        seen.add(pair);
        deduped.push({key: tag.key, value: tag.value});
    }
    deduped.sort((a, b) => (a.key === b.key ? compareStrings(a.value, b.value) : compareStrings(a.key, b.key)));
    return deduped;
};

export const tagSetKey = (tags: ReadonlyArray<{key: string; value: string}>): string => {
    return canonicalTags(tags)
        .map((tag) => tag.key + '\u0000' + tag.value)
        .join('\u0001');
};

export const topTagSets = (spans: QuickAddSpan[], knownKeys: ReadonlySet<string>, limit = QUICK_ADD_LIMIT): QuickAddSet[] => {
    interface GroupedSet {
        key: string;
        tags: InputTag[];
        label: string;
        count: number;
        lastUsed: number;
    }
    const grouped = new Map<string, GroupedSet>();
    for (const span of spans) {
        const deduped = canonicalTags(span.tags || []);
        if (deduped.length === 0 || deduped.some((tag) => !knownKeys.has(tag.key))) {
            continue;
        }
        const key = tagSetKey(deduped);
        const label = deduped.map((tag) => `${tag.key}:${tag.value}`).join(' ');
        const lastUsed = moment(span.start).valueOf();
        const existing = grouped.get(key);
        if (existing) {
            existing.count += 1;
            existing.lastUsed = Math.max(existing.lastUsed, lastUsed);
        } else {
            grouped.set(key, {key, tags: deduped, label, count: 1, lastUsed});
        }
    }
    return Array.from(grouped.values())
        .sort((a, b) => b.count - a.count || b.lastUsed - a.lastUsed || compareStrings(a.key, b.key))
        .slice(0, limit)
        .map((set) => ({
            tags: set.tags,
            label: set.label,
            key: set.key,
            count: set.count,
        }));
};
