import {gql} from '@apollo/client';

const quickAddTagSetFields = gql`
    fragment QuickAddTagSetFields on QuickAddTagSet {
        id
        name
        profileId
        tags {
            key
            value
        }
    }
`;

export const QuickAddTagSets = gql`
    query QuickAddTagSets {
        quickAddTagSets {
            ...QuickAddTagSetFields
        }
    }
    ${quickAddTagSetFields}
`;

export const CreateQuickAddTagSet = gql`
    mutation CreateQuickAddTagSet($name: String!, $tags: [InputTimeSpanTag!]!) {
        createQuickAddTagSet(name: $name, tags: $tags) {
            ...QuickAddTagSetFields
        }
    }
    ${quickAddTagSetFields}
`;

export const UpdateQuickAddTagSet = gql`
    mutation UpdateQuickAddTagSet($id: Int!, $name: String!, $tags: [InputTimeSpanTag!]!) {
        updateQuickAddTagSet(id: $id, name: $name, tags: $tags) {
            ...QuickAddTagSetFields
        }
    }
    ${quickAddTagSetFields}
`;

export const RemoveQuickAddTagSet = gql`
    mutation RemoveQuickAddTagSet($id: Int!) {
        removeQuickAddTagSet(id: $id) {
            ...QuickAddTagSetFields
        }
    }
    ${quickAddTagSetFields}
`;
