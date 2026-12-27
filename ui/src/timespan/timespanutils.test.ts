import moment from 'moment';
import {TimeSpanItem} from '../gql/types';
import {nextPageCursorKey, toGroupedTimeSpanProps} from './timespanutils';

const timeSpanItem = (overrides: Partial<TimeSpanItem>): TimeSpanItem => ({
    id: 1,
    start: '2026-12-25T10:00:00',
    end: '2026-12-25T11:00:00',
    oldStart: null,
    note: '',
    profileId: 1,
    tags: [],
    ...overrides,
});

describe('nextPageCursorKey', () => {
    it('returns a key for a full page at offset 0', () => {
        expect(nextPageCursorKey({startId: 1, offset: 0, pageSize: 30}, null)).toBe('1:0');
    });

    it('returns a key for subsequent full pages', () => {
        expect(nextPageCursorKey({startId: 1, offset: 30, pageSize: 30}, '1:0')).toBe('1:30');
        expect(nextPageCursorKey({startId: 1, offset: 60, pageSize: 30}, null)).toBe('1:60');
    });

    it('stops once the last page was partial', () => {
        expect(nextPageCursorKey({startId: 1, offset: 60, pageSize: 30}, null)).toBe('1:60');
        expect(nextPageCursorKey({startId: 1, offset: 75, pageSize: 30}, null)).toBeNull();
    });

    it('stops when the current cursor key already came back empty', () => {
        expect(nextPageCursorKey({startId: 1, offset: 30, pageSize: 30}, '1:30')).toBeNull();
        expect(nextPageCursorKey({startId: 1, offset: 30, pageSize: 30}, '1:0')).toBe('1:30');
    });

    it('resets for a new startId after a refetch', () => {
        expect(nextPageCursorKey({startId: 2, offset: 30, pageSize: 30}, '1:30')).toBe('2:30');
    });
});

describe('toGroupedTimeSpanProps', () => {
    it('returns the start of the grouping day for each group', () => {
        const groups = toGroupedTimeSpanProps([timeSpanItem({})], [], moment('2026-12-25T12:00:00'));

        expect(groups).toHaveLength(1);
        expect(groups[0].day.format('YYYY-MM-DD HH:mm:ss')).toBe('2026-12-25 00:00:00');
    });

    it('uses oldStart for the grouping day of a moved span', () => {
        const groups = toGroupedTimeSpanProps(
            [timeSpanItem({start: '2026-12-25T10:00:00', oldStart: '2026-12-23T10:00:00', end: '2026-12-25T11:00:00'})],
            [],
            moment('2026-12-25T12:00:00')
        );

        expect(groups[0].day.format('YYYY-MM-DD HH:mm:ss')).toBe('2026-12-23 00:00:00');
    });
});
