import * as React from 'react';
import {DurationFormat, StatsInterval} from '../../gql/__generated__';
import {StatsRangeEntries} from '../../gql/types';
import moment from 'moment';
import {Table, TableBody, TableCell, TableRow} from '@mui/material';
import TableHead from '@mui/material/TableHead';
import TableSortLabel from '@mui/material/TableSortLabel';
import {ofInterval} from './dateformat';
import {formatDuration} from '../../utils/duration';
import {
    DATE_COLUMN,
    effectiveSort,
    Indexed,
    LABEL_COLUMN,
    nextSort,
    SortDirection,
    sortHorizontalKeys,
    sortVerticalRows,
    TableSort,
} from './tableSort';

interface DashboardTableProps {
    entries: StatsRangeEntries[];
    interval: StatsInterval;
    mode: 'vertical' | 'horizontal';
    total: boolean;
    durationFormat: DurationFormat;
    sort: TableSort | null;
    onSortChange: (sort: TableSort) => void;
}

export const DashboardTable: React.FC<DashboardTableProps> = ({
    entries,
    interval,
    mode,
    total,
    durationFormat,
    sort,
    onSortChange,
}) => {
    const indexedEntries: Indexed[] = entries
        .map((entry) => {
            const result = {
                start: entry.start,
                end: entry.end,
                data: entry.entries!.reduce((all: Record<string, number>, current) => {
                    return {...all, [current.key + ':' + current.value]: current.timeSpendInSeconds};
                }, {}),
            };
            if (total) {
                result.data['Total'] = Object.values(result.data).reduce((acc, value) => acc + value, 0);
            }
            return result;
        })
        .sort((left, right) => moment(left.start).diff(right.start));
    const dateFormat = ofInterval(interval);
    const keys = Object.keys((indexedEntries[0] && indexedEntries[0].data) || {});
    const validColumns = mode === 'vertical' ? keys : indexedEntries.map((entry) => entry.start);
    const activeSort = effectiveSort(mode, sort, validColumns);
    const headerCell = (label: string, column: string) => {
        const active = activeSort !== null && activeSort.column === column;
        const direction: SortDirection = activeSort !== null && activeSort.column === column ? activeSort.direction : 'asc';
        return (
            <TableCell key={column} sortDirection={active ? direction : false}>
                <TableSortLabel active={active} direction={direction} onClick={() => onSortChange(nextSort(sort, mode, column))}>
                    {label}
                </TableSortLabel>
            </TableCell>
        );
    };
    const verticalEntries = sortVerticalRows(indexedEntries, sort);
    const horizontalKeys = sortHorizontalKeys(keys, indexedEntries, sort);
    return (
        <div style={{overflow: 'auto', height: '100%', margin: 2}}>
            <Table size="small">
                {mode === 'vertical' ? (
                    <>
                        <TableHead>
                            <TableRow>
                                {headerCell('Date', DATE_COLUMN)}
                                {keys.map((key) => headerCell(key, key))}
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {verticalEntries.map((entry) => {
                                return (
                                    <TableRow key={entry.start}>
                                        <TableCell>{dateFormat(moment(entry.start))}</TableCell>
                                        {keys.map((key) => (
                                            <TableCell key={key + entry.start}>
                                                {formatDuration(entry.data[key], durationFormat)}
                                            </TableCell>
                                        ))}
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </>
                ) : (
                    <>
                        <TableHead>
                            <TableRow>
                                {headerCell('Tag', LABEL_COLUMN)}
                                {indexedEntries.map((entry) => headerCell(dateFormat(moment(entry.start)), entry.start))}
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {horizontalKeys.map((key) => {
                                return (
                                    <TableRow key={key}>
                                        <TableCell>{key}</TableCell>
                                        {indexedEntries.map((entry) => (
                                            <TableCell key={key + entry.start}>
                                                {formatDuration(entry.data[key], durationFormat)}
                                            </TableCell>
                                        ))}
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </>
                )}
            </Table>
        </div>
    );
};
