import {nextPageCursorKey} from './timespanutils';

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
