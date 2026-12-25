import moment from 'moment-timezone';
import {Tracker} from '../gql/types';

export const MAX_TOTALS_RANGES = 400;

export interface TotalsRange {
    start: moment.Moment;
    end: moment.Moment;
}

export const dayRange = (day: moment.Moment): TotalsRange => {
    const start = day.clone().startOf('day');
    const end = start.clone().add(1, 'day').startOf('day');
    return {start, end};
};

export const weekRange = (now: moment.Moment): TotalsRange => {
    const start = now.clone().startOf('week');
    const end = start.clone().add(1, 'week').startOf('week');
    return {start, end};
};

export const toRangeInput = (range: TotalsRange): {start: string; end: string} => ({
    start: range.start.format(),
    end: range.end.format(),
});

export const runningSeconds = (range: TotalsRange, timers: Tracker[], now: moment.Moment): number => {
    let total = 0;
    for (const timer of timers) {
        if (timer.end) {
            continue;
        }
        const start = moment(timer.start);
        const overlapStart = moment.max(start, range.start);
        const overlapEnd = moment.min(now, range.end);
        if (overlapEnd.isAfter(overlapStart)) {
            total += Math.floor(overlapEnd.diff(overlapStart, 'seconds', true));
        }
    }
    return total;
};
