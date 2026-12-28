import {buildExportUrl, filenameFromDisposition, validateRange} from './exportUrl';

describe('buildExportUrl', () => {
    it('builds a relative URL with format and date bounds', () => {
        expect(buildExportUrl({format: 'csv', from: '2026-12-01', to: '2026-12-31'})).toBe(
            'export/timespans?format=csv&from=2026-12-01&to=2026-12-31'
        );
    });

    it('encodes RFC3339 offsets in the bounds', () => {
        expect(buildExportUrl({format: 'json', from: '2026-12-01T09:00:00+02:00', to: '2026-12-01T10:00:00+02:00'})).toBe(
            'export/timespans?format=json&from=2026-12-01T09%3A00%3A00%2B02%3A00&to=2026-12-01T10%3A00%3A00%2B02%3A00'
        );
    });
});

describe('validateRange', () => {
    it('accepts a complete ordered range including equal dates', () => {
        expect(validateRange('2026-12-01', '2026-12-31')).toBeNull();
        expect(validateRange('2026-12-01', '2026-12-01')).toBeNull();
    });

    it('rejects missing bounds', () => {
        expect(validateRange('', '2026-12-31')).not.toBeNull();
        expect(validateRange('2026-12-01', '')).not.toBeNull();
    });

    it('rejects a range that starts after it ends', () => {
        expect(validateRange('2026-12-31', '2026-12-01')).not.toBeNull();
    });
});

describe('filenameFromDisposition', () => {
    it('reads the quoted filename or falls back', () => {
        expect(filenameFromDisposition('attachment; filename="traggo-timespans-2026-12-01_2026-12-31.csv"', 'fallback.csv')).toBe(
            'traggo-timespans-2026-12-01_2026-12-31.csv'
        );
        expect(filenameFromDisposition('', 'fallback.csv')).toBe('fallback.csv');
    });
});
