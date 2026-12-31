import moment from 'moment';
import './momentLocales';

describe('en-iso locale', () => {
    const sample = () => moment('2026-01-05T14:30');

    beforeAll(() => {
        moment.locale('en-iso');
    });

    afterAll(() => {
        moment.locale('en');
    });

    it('formats dates as ISO 8601 with 24h times', () => {
        const date = sample();
        expect(date.format('L')).toBe('2026-01-05');
        expect(date.format('l')).toBe('2026-01-05');
        expect(date.format('LL')).toBe('2026-01-05');
        expect(date.format('LLL')).toBe('2026-01-05 14:30');
        expect(date.format('lll')).toBe('2026-01-05 14:30');
        expect(date.format('LLLL')).toBe('Monday, 2026-01-05 14:30');
        expect(date.format('llll')).toBe('Mon, 2026-01-05 14:30');
        expect(date.format('LT')).toBe('14:30');
        expect(date.format('dddd, LL')).toBe('Monday, 2026-01-05');
        expect(moment.localeData().longDateFormat('LT')).not.toContain('A');
    });

    it('does not leak its formats into the built-in en locale', () => {
        moment.locale('en');
        expect(sample().format('L')).toBe('01/05/2026');
    });
});
