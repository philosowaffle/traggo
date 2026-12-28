export type ExportFormat = 'csv' | 'json';

export interface ExportUrlParams {
    format: ExportFormat;
    from: string;
    to: string;
}

/** Relative so the app keeps working when served under a sub-path. */
export const buildExportUrl = ({format, from, to}: ExportUrlParams): string =>
    `export/timespans?format=${encodeURIComponent(format)}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`;

/** Returns a user-facing error message, or null when the range can be exported. */
export const validateRange = (from: string, to: string): string | null => {
    if (!from || !to) {
        return 'Choose both a start date and an end date.';
    }
    if (from > to) {
        return 'The start date must be on or before the end date.';
    }
    return null;
};

export const filenameFromDisposition = (disposition: string, fallback: string): string => {
    const match = /filename="?([^";]+)"?/i.exec(disposition);
    return match ? match[1] : fallback;
};
