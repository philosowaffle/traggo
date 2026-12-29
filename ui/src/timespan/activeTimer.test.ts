import moment from 'moment';
import {DEFAULT_TITLE, buildTabTitle, elapsedSeconds, formatElapsedClock, selectPrimaryTimer, tagLabels} from './activeTimer';

describe('formatElapsedClock', () => {
    it.each([
        [0, '00:00:00'],
        [59, '00:00:59'],
        [3599, '00:59:59'],
        [3600, '01:00:00'],
        [90061, '25:01:01'],
        [360000, '100:00:00'],
        [-5, '00:00:00'],
    ])('formats %i seconds as %s', (seconds, expected) => {
        expect(formatElapsedClock(seconds)).toBe(expected);
    });
});

describe('elapsedSeconds', () => {
    it('is offset-safe', () => {
        const now = moment('2026-01-01T08:00:10Z');
        expect(elapsedSeconds('2026-01-01T10:00:00+02:00', now)).toBe(10);
    });

    it('clamps future starts to zero', () => {
        const now = moment('2026-01-01T08:00:00Z');
        expect(elapsedSeconds('2026-01-01T09:00:00Z', now)).toBe(0);
    });
});

describe('selectPrimaryTimer', () => {
    it('returns no primary for missing or empty timers', () => {
        expect(selectPrimaryTimer(undefined)).toEqual({primary: null, others: 0});
        expect(selectPrimaryTimer([])).toEqual({primary: null, others: 0});
    });

    it('returns the only timer when one is running', () => {
        const timer = {id: 1, start: '2026-01-01T10:00:00Z'};
        expect(selectPrimaryTimer([timer])).toEqual({primary: timer, others: 0});
    });

    it('picks the latest start by instant across offsets and counts the rest', () => {
        const early = {id: 1, start: '2026-01-01T10:00:00+02:00'}; // 08:00Z
        const late = {id: 2, start: '2026-01-01T09:00:00Z'}; // 09:00Z
        const middle = {id: 3, start: '2026-01-01T04:30:00-04:00'}; // 08:30Z
        expect(selectPrimaryTimer([early, late, middle])).toEqual({primary: late, others: 2});
    });

    it('breaks ties by higher id', () => {
        const a = {id: 5, start: '2026-01-01T10:00:00+02:00'}; // 08:00Z
        const b = {id: 9, start: '2026-01-01T08:00:00Z'}; // 08:00Z
        expect(selectPrimaryTimer([a, b])).toEqual({primary: b, others: 1});
    });

    it('ignores entries that already have an end', () => {
        const stopped = {id: 10, start: '2026-01-01T11:00:00Z', end: '2026-01-01T12:00:00Z'};
        const running = {id: 1, start: '2026-01-01T09:00:00Z', end: null};
        expect(selectPrimaryTimer([stopped, running])).toEqual({primary: running, others: 0});
    });
});

describe('tagLabels', () => {
    it('returns no labels for missing tags', () => {
        expect(tagLabels(undefined)).toEqual([]);
        expect(tagLabels(null)).toEqual([]);
    });

    it('keeps stored order and repeated keys', () => {
        expect(
            tagLabels([
                {key: 'project', value: 'foo'},
                {key: 'pet', value: 'a'},
                {key: 'pet', value: 'b'},
            ])
        ).toEqual(['project:foo', 'pet:a', 'pet:b']);
    });
});

describe('buildTabTitle', () => {
    it('returns the default title when idle', () => {
        expect(buildTabTitle(null, [], 0)).toBe(DEFAULT_TITLE);
    });

    it('omits tags when there are none', () => {
        expect(buildTabTitle('00:05:00', [], 0)).toBe('00:05:00 · Traggo');
    });

    it('includes tags and the others count', () => {
        expect(buildTabTitle('01:23:45', ['project:foo', 'pet:a'], 1)).toBe('01:23:45 · project:foo · pet:a · +1 · Traggo');
    });
});
