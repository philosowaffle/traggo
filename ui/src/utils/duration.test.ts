import prettyMs from 'pretty-ms';
import {DurationFormat} from '../gql/__generated__';
import {formatDuration} from './duration';
import {ofSeconds} from '../dashboard/Entry/unit';

describe('formatDuration', () => {
    it('keeps the days format unchanged by default', () => {
        expect(formatDuration(328684, DurationFormat.Days)).toBe(prettyMs(328684000));
        expect(formatDuration(328684, DurationFormat.Days)).toBe('3d 19h 18m 4s');
    });

    it('formats hours and minutes without rolling over into days', () => {
        expect(formatDuration(328684, DurationFormat.Hours)).toBe('91h 18m');
        expect(formatDuration(7200, DurationFormat.Hours)).toBe('2h 0m');
        expect(formatDuration(2700, DurationFormat.Hours)).toBe('45m');
        expect(formatDuration(42, DurationFormat.Hours)).toBe('42s');
        expect(formatDuration(0, DurationFormat.Hours)).toBe('0s');
        expect(formatDuration(443100, DurationFormat.Hours)).toBe('123h 5m');
    });

    it('truncates to the minute', () => {
        expect(formatDuration(3659, DurationFormat.Hours)).toBe('1h 0m');
    });
});

describe('ofSeconds', () => {
    it('uses minutes below 2h and hours otherwise in hours mode', () => {
        expect(ofSeconds(91 * 60 * 60, DurationFormat.Hours).short).toBe('h');
        expect(ofSeconds(60 * 60, DurationFormat.Hours).short).toBe('m');
        expect(ofSeconds(91 * 60 * 60, DurationFormat.Hours).short).not.toBe('d');
    });

    it('keeps the existing thresholds in days mode', () => {
        expect(ofSeconds(91 * 60 * 60, DurationFormat.Days).short).toBe('d');
        expect(ofSeconds(60 * 60, DurationFormat.Days).short).toBe('m');
        expect(ofSeconds(3 * 60 * 60, DurationFormat.Days).short).toBe('h');
    });
});
