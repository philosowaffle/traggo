import {TooltipProps, TooltipPayload} from 'recharts';
import {FInterval} from './dateformat';
import Paper from '@mui/material/Paper';
import {Typography} from '@mui/material';
import moment from 'moment-timezone';
import {DurationFormat} from '../../gql/__generated__';
import {formatDuration} from '../../utils/duration';
import * as React from 'react';

export const TagTooltip = ({
    active,
    payload,
    dateFormat,
    total,
    durationFormat,
}: TooltipProps & {dateFormat: FInterval; total: boolean; durationFormat: DurationFormat}) => {
    if (active && payload) {
        const first = payload[0];
        const start = dateFormat(moment(first.payload.start));
        const end = dateFormat(moment(first.payload.end));

        return (
            <Paper style={{padding: 10}} elevation={4}>
                {first && <Typography variant={'subtitle2'}>{start === end ? `${start}` : `${start} - ${end}`}</Typography>}
                {payload.map((entry) => (
                    <Typography key={entry.name}>
                        {entry.name}: {formatDuration(entry.payload.data[entry.name] as number, durationFormat)}
                    </Typography>
                ))}
                {total ? (
                    <Typography>
                        Total:
                        {formatDuration(sum(payload), durationFormat)}
                    </Typography>
                ) : undefined}
            </Paper>
        );
    }

    return null;
};

const sum = (payload: readonly TooltipPayload[]): number =>
    payload.reduce((acc, entry) => (acc + entry.payload.data[entry.name]) as number, 0);
