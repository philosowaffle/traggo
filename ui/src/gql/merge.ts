import {gql} from '@apollo/client';

const accountMergeResultFields = gql`
    fragment AccountMergeResultFields on AccountMergeResult {
        dryRun
        sourceUsername
        targetUsername
        timeSpans
        tags
        dashboards
        quickAddTagSets
        devicesRevoked
        globalTags
        globalDashboards
        conflictingGlobalTagKeys
        renamedGlobalDashboards {
            from
            to
        }
        targetProfiles {
            id
            name
            timeSpanCount
        }
        profiles {
            sourceProfileId
            sourceProfileName
            targetProfileId
            targetProfileName
            newProfile
            timeSpans
            tags
            dashboards
            quickAddTagSets
            conflictingTagKeys
            renamedDashboards {
                from
                to
            }
            renamedQuickAddTagSets {
                from
                to
            }
        }
    }
`;

export const MergeUsers = gql`
    mutation MergeUsers($sourceId: Int!, $targetId: Int!, $mappings: [InputProfileMergeMapping!]!, $dryRun: Boolean!) {
        mergeUsers(sourceId: $sourceId, targetId: $targetId, mappings: $mappings, dryRun: $dryRun) {
            ...AccountMergeResultFields
        }
    }
    ${accountMergeResultFields}
`;
