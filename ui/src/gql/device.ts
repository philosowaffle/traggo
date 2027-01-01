import {gql} from '@apollo/client';

export const Devices = gql`
    query Devices {
        devices {
            id
            name
            type
            createdAt
            activeAt
            expiresAt
        }
        currentDevice {
            id
        }
    }
`;
export const RemoveDevice = gql`
    mutation RemoveDevice($id: Int!) {
        removeDevice(id: $id) {
            id
        }
    }
`;
export const UpdateDevice = gql`
    mutation UpdateDevice($id: Int!, $name: String!, $deviceType: DeviceType!) {
        updateDevice(id: $id, name: $name, type: $deviceType) {
            id
        }
    }
`;

export const CreateDevice = gql`
    mutation CreateDevice($name: String!, $deviceType: DeviceType!, $expiresInDays: Int) {
        device: createDevice(name: $name, type: $deviceType, expiresInDays: $expiresInDays) {
            token
        }
    }
`;
