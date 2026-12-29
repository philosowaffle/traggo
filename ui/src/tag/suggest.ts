import {TagsQuery, SuggestTagValueQuery, SuggestTagValueQueryVariables} from '../gql/__generated__';
import * as gqlTags from '../gql/tags';
import {useQuery, QueryResult} from '@apollo/client';
import {TagSelectorEntry, specialTag} from './tagSelectorEntry';
import {profileHeaders} from '../provider/profileHeader';

export const isTagAvailable = (tag: {profileId?: number | null; global: boolean; hidden: boolean}, profileId?: number): boolean =>
    !tag.hidden && (profileId === undefined || tag.profileId === profileId || tag.global);

export const useSuggest = (
    tagResult: QueryResult<TagsQuery, {}>,
    inputValue: string,
    usedTags: TagSelectorEntry[],
    skipValue = false,
    allowDuplicateKeys = false,
    createTags = true,
    profileId?: number
): TagSelectorEntry[] => {
    const [tagKeySomeCase, tagValue] = inputValue.split(':');
    const tagKey = tagKeySomeCase.toLowerCase();

    const exactMatch = ((tagResult.data && tagResult.data.tags) || []).find(
        (tag) => tag.key === tagKey && isTagAvailable(tag, profileId)
    );

    const valueResult = useQuery<SuggestTagValueQuery, SuggestTagValueQueryVariables>(gqlTags.SuggestTagValue, {
        variables: {tag: tagKey, query: tagValue},
        context: profileId === undefined ? undefined : {headers: profileHeaders(profileId)},
        skip: exactMatch === undefined || skipValue || tagValue === undefined,
        fetchPolicy: 'no-cache',
    });

    const usedKeys = usedTags.map((t) => t.tag.key);

    if (exactMatch && tagValue !== undefined && !skipValue && (allowDuplicateKeys || usedKeys.indexOf(exactMatch.key) === -1)) {
        const usedValues = usedTags.filter((t) => t.tag.key === tagKey).map((t) => t.value);
        return suggestTagValue(exactMatch, tagValue, valueResult, usedValues, createTags, profileId);
    } else {
        return suggestTag(exactMatch, tagResult, tagKey, usedKeys, allowDuplicateKeys, createTags, profileId);
    }
};

const suggestTag = (
    exactMatch: TagSelectorEntry['tag'] | undefined,
    tagResult: QueryResult<TagsQuery, {}>,
    tagKey: string,
    usedTags: string[],
    allowDuplicateKeys: boolean,
    createTags: boolean,
    profileId?: number
) => {
    if (!tagResult.data || tagResult.data.tags === null) {
        return [];
    }

    let availableTags = (tagResult.data.tags || [])
        .filter((tag) => isTagAvailable(tag, profileId))
        .filter((tag) => allowDuplicateKeys || usedTags.indexOf(tag.key) === -1)
        .filter((tag) => tag.key.indexOf(tagKey) === 0);

    if (tagKey && !exactMatch && createTags) {
        availableTags = [specialTag(tagKey, 'new', profileId), ...availableTags];
    }

    if (usedTags.indexOf(tagKey) !== -1 && !allowDuplicateKeys) {
        availableTags = [specialTag(tagKey, 'used', profileId), ...availableTags];
    }

    return availableTags
        .sort((a, b) => b.usages - a.usages)
        .slice(0, 5)
        .map((tag) => ({tag, value: ''}));
};

const suggestTagValue = (
    exactMatch: TagSelectorEntry['tag'],
    tagValue: string,
    valueResult: QueryResult<SuggestTagValueQuery, SuggestTagValueQueryVariables>,
    usedValues: string[],
    includeInputValueOnNoMatch: boolean,
    profileId?: number
): TagSelectorEntry[] => {
    let someValues = (valueResult.data && valueResult.data.values) || [];

    if (includeInputValueOnNoMatch && someValues.indexOf(tagValue) === -1) {
        someValues = [tagValue, ...someValues];
    }

    if (someValues.length === 0 && !includeInputValueOnNoMatch) {
        return [{tag: specialTag(exactMatch.key, 'no_values', profileId), value: tagValue}];
    }

    someValues = someValues.filter((val) => usedValues.indexOf(val) === -1);
    if (someValues.length === 0 && !includeInputValueOnNoMatch) {
        return [{tag: specialTag(exactMatch.key, 'all_values_used', profileId), value: ''}];
    }

    return someValues.map((val) => ({tag: exactMatch, value: val}));
};
