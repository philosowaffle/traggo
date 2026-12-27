import moment from 'moment-timezone';
import {Tracker} from '../gql/types';
import {dayRange, runningSeconds, toRangeInput, weekRange} from './totals';

const timer = (start: string, end: string | null = null): Tracker => ({
    id: 1,
    start,
    end,
    oldStart: null,
    note: '',
    profileId: 1,
    tags: [],
});

describe('dayRange', () => {
    it('covers local midnight to the next local midnight', () => {
        const range = dayRange(moment('2026-12-25T15:30:00'));
        expect(range.start.format('YYYY-MM-DD HH:mm:ss')).toBe('2026-12-25 00:00:00');
        expect(range.end.format('YYYY-MM-DD HH:mm:ss')).toBe('2026-12-26 00:00:00');
        expect(range.end.diff(range.start, 'hours')).toBe(24);
    });

    it('covers 23 hours on a spring-forward DST day', () => {
        const range = dayRange(moment.tz('2021-03-14T12:00:00', 'America/New_York'));
        expect(range.start.format('YYYY-MM-DD HH:mm Z')).toBe('2021-03-14 00:00 -05:00');
        expect(range.end.format('YYYY-MM-DD HH:mm Z')).toBe('2021-03-15 00:00 -04:00');
        expect(range.end.diff(range.start, 'hours')).toBe(23);
    });

    it('covers 25 hours on a fall-back DST day', () => {
        const range = dayRange(moment.tz('2021-11-07T12:00:00', 'America/New_York'));
        expect(range.start.format('YYYY-MM-DD HH:mm Z')).toBe('2021-11-07 00:00 -04:00');
        expect(range.end.format('YYYY-MM-DD HH:mm Z')).toBe('2021-11-08 00:00 -05:00');
        expect(range.end.diff(range.start, 'hours')).toBe(25);
    });
});

describe('weekRange', () => {
    it('follows a locale with Monday as the first day of the week', () => {
        moment.defineLocale('test-monday', {
            parentLocale: 'en',
            week: {
                dow: 1,
                doy: 4,
            },
        });
        const original = moment.locale();
        moment.locale('test-monday');
        try {
            const range = weekRange(moment('2026-12-25T12:00:00'));
            expect(range.start.format('YYYY-MM-DD dddd')).toBe('2026-12-21 Monday');
            expect(range.end.format('YYYY-MM-DD dddd')).toBe('2026-12-28 Monday');
        } finally {
            moment.locale(original);
        }
    });
});

describe('toRangeInput', () => {
    it('formats the range with its timezone offset', () => {
        const range = dayRange(moment.tz('2021-03-14T12:00:00', 'America/New_York'));
        expect(toRangeInput(range)).toEqual({
            start: '2021-03-14T00:00:00-05:00',
            end: '2021-03-15T00:00:00-04:00',
        });
    });
});

describe('runningSeconds', () => {
    it('splits a timer started yesterday across yesterday and today', () => {
        const now = moment('2026-12-25T01:00:00');
        const timers = [timer(moment('2026-12-24T23:00:00').format())];
        const yesterday = dayRange(moment('2026-12-24T12:00:00'));
        const today = dayRange(now);

        expect(runningSeconds(yesterday, timers, now)).toBe(3600);
        expect(runningSeconds(today, timers, now)).toBe(3600);
    });

    it('returns zero when the timer has not started inside the range', () => {
        const timers = [timer(moment('2026-12-25T10:00:00').format())];
        const yesterday = dayRange(moment('2026-12-24T12:00:00'));

        expect(runningSeconds(yesterday, timers, moment('2026-12-25T10:30:00'))).toBe(0);
    });

    it('ignores timers that already have an end', () => {
        const timers = [timer(moment('2026-12-25T09:00:00').format(), moment('2026-12-25T10:00:00').format())];
        const today = dayRange(moment('2026-12-25T12:00:00'));

        expect(runningSeconds(today, timers, moment('2026-12-25T12:00:00'))).toBe(0);
    });
});
