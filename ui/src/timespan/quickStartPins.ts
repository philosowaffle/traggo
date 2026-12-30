import {InputTag} from '../tag/tagSelectorEntry';
import {QuickAddSet, canonicalTags, tagSetKey} from './quickadd';

export interface QuickStartPinLike {
    id: number;
    global: boolean;
    profileId?: number | null;
    tags: ReadonlyArray<{key: string; value: string}>;
}

export interface VisiblePin {
    id: number;
    global: boolean;
    profileId?: number | null;
    tags: InputTag[];
    label: string;
    key: string;
}

export const visiblePins = (pins: ReadonlyArray<QuickStartPinLike>, knownKeys: ReadonlySet<string>): VisiblePin[] => {
    const seen = new Set<string>();
    const result: VisiblePin[] = [];
    const ordered = [...pins].sort((a, b) => a.id - b.id);
    for (const pin of ordered) {
        const tags = canonicalTags(pin.tags);
        if (tags.length === 0 || tags.some((tag) => !knownKeys.has(tag.key))) {
            continue;
        }
        const key = tagSetKey(tags);
        if (seen.has(key)) {
            continue;
        }
        seen.add(key);
        result.push({
            id: pin.id,
            global: pin.global,
            profileId: pin.profileId,
            tags,
            label: tags.map((tag) => `${tag.key}:${tag.value}`).join(' '),
            key,
        });
    }
    return result;
};

export const hidePinned = (autoSets: ReadonlyArray<QuickAddSet>, pins: ReadonlyArray<VisiblePin>): QuickAddSet[] => {
    const pinned = new Set(pins.map((pin) => pin.key));
    return autoSets.filter((set) => !pinned.has(set.key));
};
