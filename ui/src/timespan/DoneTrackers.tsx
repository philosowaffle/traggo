import * as React from 'react';
import {useQuery} from '@apollo/client';
import * as gqlTimeSpan from '../gql/timeSpan';
import * as gqlTag from '../gql/tags';
import {TimeSpan, TimeSpanProps} from './TimeSpan';
import {DurationFormat, TagsQuery, TimeSpansQuery, TimeSpansQueryVariables, TrackersQuery} from '../gql/__generated__';
import {useInterval} from '../utils/hooks';
import moment from 'moment';
import {Typography} from '@mui/material';
import {GroupedTimeSpanProps, nextPageCursorKey, toGroupedTimeSpanProps} from './timespanutils';
import {TagSelectorEntry} from '../tag/tagSelectorEntry';
import {isSameDate} from '../utils/time';
import {useSettings} from '../gql/settings';
import {formatDuration} from '../utils/duration';
import {dayRange, MAX_TOTALS_RANGES} from './totals';
import {useTimeSpanTotals} from './useTimeSpanTotals';

interface DoneTrackersProps {
    addTagsToTracker?: (entries: TagSelectorEntry[]) => void;
}

export const DoneTrackers: React.FC<DoneTrackersProps> = ({addTagsToTracker}) => {
    const trackersResult = useQuery<TimeSpansQuery, TimeSpansQueryVariables>(gqlTimeSpan.TimeSpans, {
        variables: {cursor: {pageSize: 30}},
    });
    const loading = React.useRef(false);
    const emptyPageKey = React.useRef<string | null>(null);
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const timersResult = useQuery<TrackersQuery>(gqlTimeSpan.Trackers);
    const hasRunningTimer = (timersResult.data?.timers?.length ?? 0) > 0;
    const {durationFormat} = useSettings();
    const [currentDate, setCurrentDate] = React.useState(moment());
    const [now, setNow] = React.useState(moment());
    const loadMoreRef = React.useRef<HTMLDivElement | null>(null);
    useInterval(
        () => {
            const next = moment();
            if (!isSameDate(currentDate, next)) {
                setCurrentDate(next);
            }
            if (hasRunningTimer || !isSameDate(now, next)) {
                setNow(next);
            }
        },
        1000,
        true
    );

    const fetchMore = React.useCallback(() => {
        if (!trackersResult || !trackersResult.data || trackersResult.loading || loading.current) {
            return;
        }
        const {offset, pageSize, startId} = trackersResult.data.timeSpans.cursor;
        const key = nextPageCursorKey({startId, offset, pageSize}, emptyPageKey.current);
        if (key === null) {
            return;
        }
        loading.current = true;
        trackersResult
            .fetchMore({
                variables: {
                    cursor: {
                        startId,
                        offset,
                        pageSize,
                    },
                },
                updateQuery: (prev, {fetchMoreResult}): TimeSpansQuery => {
                    if (!fetchMoreResult) {
                        return prev;
                    }

                    return {
                        timeSpans: {
                            __typename: 'PagedTimeSpans',
                            timeSpans: [...prev.timeSpans.timeSpans, ...fetchMoreResult.timeSpans.timeSpans],
                            cursor: fetchMoreResult.timeSpans.cursor,
                        },
                    };
                },
            })
            .then((r) => {
                if (r.data && r.data.timeSpans && r.data.timeSpans.timeSpans.length === 0) {
                    emptyPageKey.current = key;
                }
            })
            .catch(() => {})
            .finally(() => {
                loading.current = false;
            });
    }, [trackersResult]);

    // Loads the next page once the sentinel div at the bottom of the list scrolls into view,
    // replacing react-infinite's windowed/virtualized approach - this list is a personal time
    // log, not large enough to need DOM virtualization.
    React.useEffect(() => {
        const target = loadMoreRef.current;
        if (!target) {
            return;
        }
        const observer = new IntersectionObserver(
            (entries) => {
                if (entries[0].isIntersecting) {
                    fetchMore();
                }
            },
            {rootMargin: '2000px 0px'}
        );
        observer.observe(target);
        return () => observer.disconnect();
    }, [fetchMore]);

    const values: GroupedTimeSpanProps = React.useMemo(() => {
        if (
            trackersResult.error ||
            trackersResult.loading ||
            !trackersResult.data ||
            trackersResult.data.timeSpans === null ||
            tagsResult.error ||
            tagsResult.loading ||
            !tagsResult.data ||
            tagsResult.data.tags == null
        ) {
            return [];
        }
        return toGroupedTimeSpanProps(trackersResult.data.timeSpans.timeSpans, tagsResult.data.tags, currentDate);
    }, [trackersResult, tagsResult, currentDate]);

    const ranges = React.useMemo(() => values.slice(0, MAX_TOTALS_RANGES).map((value) => dayRange(value.day)), [values]);
    const totals = useTimeSpanTotals(ranges, now);

    return (
        <div style={{marginTop: 10}}>
            {values.map(({key, timeSpans}, index) => (
                <DatedTimeSpans
                    key={key}
                    name={key}
                    timeSpans={timeSpans}
                    total={totals[index] ?? null}
                    durationFormat={durationFormat}
                    addTagsToTracker={addTagsToTracker}
                />
            ))}
            <div ref={loadMoreRef} />
        </div>
    );
};

const DatedTimeSpans: React.FC<
    {
        name: string;
        timeSpans: TimeSpanProps[];
        total: number | null;
        durationFormat: DurationFormat;
    } & DoneTrackersProps
> = ({name, timeSpans, total, durationFormat, addTagsToTracker}) => {
    return (
        <div key={name}>
            <Typography key={name} align="center" variant={'h5'}>
                {name}
            </Typography>
            {total !== null ? (
                <Typography align="center" variant="subtitle2" color="text.secondary">
                    Total: {formatDuration(total, durationFormat)}
                </Typography>
            ) : null}
            {timeSpans.map((timeSpanProps) => (
                <TimeSpan key={timeSpanProps.id} {...timeSpanProps} addTagsToTracker={addTagsToTracker} />
            ))}
        </div>
    );
};
