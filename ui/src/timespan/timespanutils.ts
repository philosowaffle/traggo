import {Tracker, Tag, TimeSpanItem} from '../gql/types';
import {toTagSelectorEntry} from '../tag/tagSelectorEntry';
import moment from 'moment';
import {TimeSpanProps} from './TimeSpan';

export const toTimeSpanProps = (timers: Tracker[], tags: Tag[]): TimeSpanProps[] => {
    return [...timers].map((timer) => {
        const tagEntries = toTagSelectorEntry(tags, timer.tags || [], timer.profileId);
        const range: TimeSpanProps['range'] = {from: moment.parseZone(timer.start)};
        if (timer.end) {
            range.to = moment.parseZone(timer.end);
        }
        return {
            id: timer.id,
            profileId: timer.profileId,
            range: {
                ...range,
                oldFrom: timer.oldStart ? moment(timer.oldStart) : undefined,
            },
            initialTags: tagEntries,
            note: timer.note,
        };
    });
};

type GroupedByIndex = Record<string, TimeSpanItem[]>;
const group =
    (startOfTomorrow: moment.Moment, startOfToday: moment.Moment, startOfYesterday: moment.Moment) =>
    (a: GroupedByIndex, current: TimeSpanItem): GroupedByIndex => {
        const startTime = moment(current.oldStart || current.start);
        let date = `${startTime.format('dddd')}, ${startTime.format('LL')}`;
        if (startTime.isBetween(startOfToday, startOfTomorrow)) {
            date = `${date} (today)`;
        } else if (startTime.isBetween(startOfYesterday, startOfToday)) {
            date = `${date} (yesterday)`;
        }
        a[date] = [...(a[date] || []), current];
        return a;
    };

export type GroupedTimeSpanProps = Array<{key: string; day: moment.Moment; timeSpans: TimeSpanProps[]}>;

export type TimeSpanCursor = {
    startId: number;
    offset: number;
    pageSize: number;
};

// Determines the key to use for fetching the next page of finished time spans.
// Returns null once the list is exhausted: a partial page means there are no more
// spans, and we remember any cursor key that came back empty so we don't refetch it.
export const nextPageCursorKey = (cursor: TimeSpanCursor, emptyKey: string | null): string | null => {
    if (cursor.offset % cursor.pageSize !== 0) {
        return null;
    }
    const key = `${cursor.startId}:${cursor.offset}`;
    if (key === emptyKey) {
        return null;
    }
    return key;
};

export const toGroupedTimeSpanProps = (timeSpans: TimeSpanItem[], tags: Tag[], now: moment.Moment): GroupedTimeSpanProps => {
    const datesWithTimeSpans: GroupedByIndex = timeSpans.reduce(
        group(
            moment(now).add(1, 'day').startOf('day'),
            moment(now).startOf('day'),
            moment(now).subtract(1, 'day').startOf('day')
        ),
        {}
    );
    return Object.keys(datesWithTimeSpans).map((key) => {
        const groupedTimeSpans = datesWithTimeSpans[key];
        const groupingTime = moment(groupedTimeSpans[0].oldStart || groupedTimeSpans[0].start);
        return {
            key,
            day: groupingTime.startOf('day'),
            timeSpans: toTimeSpanProps(groupedTimeSpans, tags),
        };
    });
};
