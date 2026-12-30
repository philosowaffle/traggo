import {gql} from '@apollo/client';

const tagFields = gql`
    fragment TagDefinitionFields on TagDefinition {
        color
        description
        key
        usages
        profileId
        global
        globalColor
        hidden
        overrides {
            profileId
            color
            hidden
        }
    }
`;

export const SuggestTag = gql`
    query SuggestTag($query: String!) {
        tags: suggestTag(query: $query) {
            ...TagDefinitionFields
        }
    }
    ${tagFields}
`;

export const Tags = gql`
    query Tags {
        tags {
            ...TagDefinitionFields
        }
    }
    ${tagFields}
`;
export const SuggestTagValue = gql`
    query SuggestTagValue($tag: String!, $query: String!) {
        values: suggestTagValue(key: $tag, query: $query)
    }
`;

export const AddTag = gql`
    mutation AddTag($name: String!, $color: String!, $description: String, $global: Boolean) {
        createTag(key: $name, color: $color, description: $description, global: $global) {
            ...TagDefinitionFields
        }
    }
    ${tagFields}
`;

export const UpdateTag = gql`
    mutation UpdateTag($key: String!, $newKey: String, $color: String!, $description: String) {
        updateTag(key: $key, newKey: $newKey, color: $color, description: $description) {
            ...TagDefinitionFields
        }
    }
    ${tagFields}
`;

export const RemoveTag = gql`
    mutation RemoveTag($key: String!) {
        removeTag(key: $key) {
            ...TagDefinitionFields
        }
    }
    ${tagFields}
`;

export const SetTagProfileOverride = gql`
    mutation SetTagProfileOverride($key: String!, $color: String, $hidden: Boolean!) {
        setTagProfileOverride(key: $key, color: $color, hidden: $hidden) {
            ...TagDefinitionFields
        }
    }
    ${tagFields}
`;

export const CopyTagsToProfile = gql`
    mutation CopyTagsToProfile($toProfileId: Int!, $keys: [String!]!) {
        copyTagsToProfile(toProfileId: $toProfileId, keys: $keys) {
            copied
            skipped
        }
    }
`;

export const MakeTagGlobal = gql`
    mutation MakeTagGlobal($key: String!, $dryRun: Boolean!) {
        makeTagGlobal(key: $key, dryRun: $dryRun) {
            tag {
                ...TagDefinitionFields
            }
            absorbed {
                profileId
                profileName
                colorOverride
                descriptionDiffered
            }
        }
    }
    ${tagFields}
`;
