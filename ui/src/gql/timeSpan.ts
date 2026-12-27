import {gql} from '@apollo/client';

export const Trackers = gql`
    query Trackers {
        timers {
            id
            start
            end
            tags {
                key
                value
            }
            oldStart
            note
            profileId
        }
    }
`;

export const TimeSpansInRange = gql`
    query TimeSpansInRange($start: Time!, $end: Time!) {
        timeSpans(fromInclusive: $start, toInclusive: $end) {
            timeSpans {
                id
                start
                end
                tags {
                    key
                    value
                }
                oldStart
                note
                profileId
            }
            cursor {
                startId
                offset
                pageSize
            }
        }
    }
`;

export const TimeSpans = gql`
    query TimeSpans($cursor: InputCursor) {
        timeSpans(cursor: $cursor) @connection(key: "AllTimeSpans") {
            timeSpans {
                id
                start
                end
                tags {
                    key
                    value
                }
                oldStart
                note
                profileId
            }
            cursor {
                startId
                offset
                pageSize
            }
        }
    }
`;

export const RecentTimeSpans = gql`
    query RecentTimeSpans($cursor: InputCursor) {
        timeSpans(cursor: $cursor) {
            timeSpans {
                id
                start
                end
                tags {
                    key
                    value
                }
                oldStart
                note
                profileId
            }
            cursor {
                startId
                offset
                pageSize
            }
        }
    }
`;

export const TimeSpanTotals = gql`
    query TimeSpanTotals($ranges: [Range!]!) {
        timeSpanTotals(ranges: $ranges) {
            start
            end
            timeSpendInSeconds
        }
    }
`;

export const StartTimer = gql`
    mutation StartTimer($start: Time!, $tags: [InputTimeSpanTag!], $note: String!) {
        createTimeSpan(start: $start, tags: $tags, note: $note) {
            id
            start
            end
            tags {
                key
                value
            }
            oldStart
            note
            profileId
        }
    }
`;

export const StopTimer = gql`
    mutation StopTimer($id: Int!, $end: Time!) {
        stopTimeSpan(id: $id, end: $end) {
            id
            start
            end
            tags {
                key
                value
            }
            oldStart
            note
            profileId
        }
    }
`;

export const AddTimeSpan = gql`
    mutation AddTimeSpan($start: Time!, $end: Time!, $tags: [InputTimeSpanTag!], $note: String!) {
        createTimeSpan(start: $start, end: $end, tags: $tags, note: $note) {
            id
            start
            end
            tags {
                key
                value
            }
            oldStart
            note
            profileId
        }
    }
`;

export const UpdateTimeSpan = gql`
    mutation UpdateTimeSpan($id: Int!, $start: Time!, $end: Time, $tags: [InputTimeSpanTag!], $oldStart: Time, $note: String!) {
        updateTimeSpan(id: $id, start: $start, end: $end, tags: $tags, oldStart: $oldStart, note: $note) {
            id
            start
            end
            tags {
                key
                value
            }
            oldStart
            note
            profileId
        }
    }
`;
export const RemoveTimeSpan = gql`
    mutation RemoveTimeSpan($id: Int!) {
        removeTimeSpan(id: $id) {
            id
        }
    }
`;
