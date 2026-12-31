import moment from 'moment';

export type SortDirection = 'asc' | 'desc';

export interface TableSort {
    mode: 'vertical' | 'horizontal';
    column: string;
    direction: SortDirection;
}

export interface Indexed {
    start: string;
    end: string;
    data: Record<string, number>;
}

export const DATE_COLUMN = '__date';
export const LABEL_COLUMN = '__label';
export const TOTAL_KEY = 'Total';

const compareOutsideDirection = (left: number, right: number, direction: SortDirection): number =>
    direction === 'asc' ? left - right : right - left;

const isDate = (column: string): boolean => column === DATE_COLUMN;

// Next sort after a header click: a new column starts at 'asc'; the active column flips direction.
// Vertical tables show Date ascending as their default active sort, so clicking Date first goes to desc.
export const nextSort = (current: TableSort | null, mode: TableSort['mode'], column: string): TableSort => {
    const sameMode = current !== null && current.mode === mode;
    let activeColumn: string | null = null;
    let activeDirection: SortDirection = 'asc';
    if (sameMode) {
        activeColumn = current.column;
        activeDirection = current.direction;
    } else if (mode === 'vertical') {
        // Vertical tables show Date ascending as their default active sort.
        activeColumn = DATE_COLUMN;
    }
    if (activeColumn === column) {
        return {mode, column, direction: activeDirection === 'asc' ? 'desc' : 'asc'};
    }
    return {mode, column, direction: 'asc'};
};

const sortVerticalByDate = (rows: Indexed[]): Indexed[] =>
    [...rows].sort((left, right) => moment(left.start).valueOf() - moment(right.start).valueOf());

// Vertical: sorts rows (Indexed[]). DATE_COLUMN compares moment(start); a key compares data[key] ?? 0.
// Starts from the date-asc order. An invalid or other-mode sort falls back to date asc.
export const sortVerticalRows = (rows: Indexed[], sort: TableSort | null): Indexed[] => {
    const base = sortVerticalByDate(rows);
    if (!sort || sort.mode !== 'vertical') {
        return base;
    }
    const column = sort.column;
    const knownKey = column === DATE_COLUMN || base.some((row) => column in row.data);
    if (!knownKey) {
        return base;
    }
    return [...base].sort((left, right) => {
        if (isDate(column)) {
            return compareOutsideDirection(moment(left.start).valueOf(), moment(right.start).valueOf(), sort.direction);
        }
        return compareOutsideDirection(left.data[column] ?? 0, right.data[column] ?? 0, sort.direction);
    });
};

// Horizontal: sorts keys (string[]). LABEL_COLUMN uses localeCompare; a column id equal to some row's
// `start` compares that row's data[key] ?? 0. The Total key is always last. Invalid sort => keys unchanged.
export const sortHorizontalKeys = (keys: string[], rows: Indexed[], sort: TableSort | null): string[] => {
    const copy = [...keys];
    if (!sort || sort.mode !== 'horizontal') {
        return copy;
    }
    const sortable = copy.filter((key) => key !== TOTAL_KEY);
    const totalKey = copy.find((key) => key === TOTAL_KEY);
    let sorted: string[];
    if (sort.column === LABEL_COLUMN) {
        sorted = [...sortable].sort((left, right) => {
            const compared = left.localeCompare(right);
            return sort.direction === 'asc' ? compared : -compared;
        });
    } else {
        const row = rows.find((candidate) => candidate.start === sort.column);
        if (!row) {
            return copy;
        }
        sorted = [...sortable].sort((left, right) =>
            compareOutsideDirection(row.data[left] ?? 0, row.data[right] ?? 0, sort.direction)
        );
    }
    if (totalKey !== undefined) {
        sorted.push(totalKey);
    }
    return sorted;
};

// What the header shows: vertical with no valid sort => {DATE_COLUMN, 'asc'}; horizontal => null.
export const effectiveSort = (
    mode: TableSort['mode'],
    sort: TableSort | null,
    validColumns: string[]
): {column: string; direction: SortDirection} | null => {
    const isValid =
        sort !== null &&
        sort.mode === mode &&
        (mode === 'vertical'
            ? sort.column === DATE_COLUMN || validColumns.includes(sort.column)
            : sort.column === LABEL_COLUMN || validColumns.includes(sort.column));
    if (isValid) {
        return {column: sort.column, direction: sort.direction};
    }
    return mode === 'vertical' ? {column: DATE_COLUMN, direction: 'asc'} : null;
};
