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

const quickStartPinFields = gql`
    fragment QuickStartPinFields on QuickStartPin {
        id
        global
        profileId
        tags {
            key
            value
        }
    }
`;

export const QuickStartPins = gql`
    query QuickStartPins {
        quickStartPins {
            ...QuickStartPinFields
        }
    }
    ${quickStartPinFields}
`;

export const PinQuickStart = gql`
    mutation PinQuickStart($tags: [InputTimeSpanTag!]!, $global: Boolean!) {
        pinQuickStart(tags: $tags, global: $global) {
            ...QuickStartPinFields
        }
    }
    ${quickStartPinFields}
`;

export const UnpinQuickStart = gql`
    mutation UnpinQuickStart($id: Int!) {
        unpinQuickStart(id: $id) {
            ...QuickStartPinFields
        }
    }
    ${quickStartPinFields}
`;
