import {gql} from '@apollo/client';

export const SuggestTag = gql`
    query SuggestTag($query: String!) {
        tags: suggestTag(query: $query) {
            color
            description
            key
        }
    }
`;

export const Tags = gql`
    query Tags {
        tags {
            color
            description
            key
            usages
        }
    }
`;
export const SuggestTagValue = gql`
    query SuggestTagValue($tag: String!, $query: String!) {
        values: suggestTagValue(key: $tag, query: $query)
    }
`;

export const AddTag = gql`
    mutation AddTag($name: String!, $color: String!, $description: String) {
        createTag(key: $name, color: $color, description: $description) {
            color
            description
            key
        }
    }
`;

export const UpdateTag = gql`
    mutation UpdateTag($key: String!, $newKey: String, $color: String!, $description: String) {
        updateTag(key: $key, newKey: $newKey, color: $color, description: $description) {
            color
            description
            key
        }
    }
`;

export const RemoveTag = gql`
    mutation RemoveTag($key: String!) {
        removeTag(key: $key) {
            color
            key
        }
    }
`;
