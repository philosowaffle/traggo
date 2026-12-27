import {filterTimersForProfile} from './useTimeSpanTotals';
import {Tracker} from '../gql/types';

const timer = (id: number, profileId: number): Tracker => ({
    id,
    start: '2026-12-27T10:00:00Z',
    end: null,
    oldStart: null,
    note: '',
    profileId,
    tags: [],
});

describe('filterTimersForProfile', () => {
    const timers = [timer(1, 1), timer(2, 2)];

    it('keeps only timers of the active profile', () => {
        expect(filterTimersForProfile(timers, 1).map((t) => t.id)).toEqual([1]);
        expect(filterTimersForProfile(timers, 2).map((t) => t.id)).toEqual([2]);
    });

    it('keeps timers from every profile in All profiles', () => {
        expect(filterTimersForProfile(timers, 'all').map((t) => t.id)).toEqual([1, 2]);
    });
});
