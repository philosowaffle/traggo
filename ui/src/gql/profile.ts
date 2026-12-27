import {gql} from '@apollo/client';

export const Profiles = gql`
    query Profiles {
        profiles {
            id
            name
            timeSpanCount
        }
    }
`;

export const CreateProfile = gql`
    mutation CreateProfile($name: String!) {
        createProfile(name: $name) {
            id
            name
            timeSpanCount
        }
    }
`;

export const UpdateProfile = gql`
    mutation UpdateProfile($id: Int!, $name: String!) {
        updateProfile(id: $id, name: $name) {
            id
            name
            timeSpanCount
        }
    }
`;

export const RemoveProfile = gql`
    mutation RemoveProfile($id: Int!, $deleteTimeSpans: Boolean!) {
        removeProfile(id: $id, deleteTimeSpans: $deleteTimeSpans) {
            id
            name
            timeSpanCount
        }
    }
`;

export const MoveProfileTimeSpans = gql`
    mutation MoveProfileTimeSpans($fromId: Int!, $toId: Int!) {
        moveProfileTimeSpans(fromId: $fromId, toId: $toId)
    }
`;

export const SetLastProfile = gql`
    mutation SetLastProfile($id: Int!) {
        setLastProfile(id: $id) {
            id
            name
            timeSpanCount
        }
    }
`;
