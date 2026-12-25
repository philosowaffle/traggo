import * as React from 'react';
import {useQuery} from '@apollo/client';
import moment from 'moment';
import {Typography} from '@mui/material';
import * as gqlTimeSpan from '../gql/timeSpan';
import {TrackersQuery} from '../gql/__generated__';
import {useSettings} from '../gql/settings';
import {useInterval} from '../utils/hooks';
import {formatDuration} from '../utils/duration';
import {isSameDate} from '../utils/time';
import {dayRange, weekRange} from './totals';
import {useTimeSpanTotals} from './useTimeSpanTotals';

export const TotalsSummary: React.FC = () => {
    const {durationFormat} = useSettings();
    const trackersResult = useQuery<TrackersQuery>(gqlTimeSpan.Trackers);
    const hasRunningTimer = (trackersResult.data?.timers?.length ?? 0) > 0;
    const [now, setNow] = React.useState(moment());
    useInterval(
        () => {
            const next = moment();
            if (hasRunningTimer || !isSameDate(now, next)) {
                setNow(next);
            }
        },
        1000,
        true
    );
    const ranges = React.useMemo(() => [dayRange(now), weekRange(now)], [now]);
    const totals = useTimeSpanTotals(ranges, now);
    const [today, week] = totals;
    if (today === null || today === undefined || week === null || week === undefined) {
        return null;
    }
    return (
        <Typography align="center" variant="subtitle1" style={{marginTop: 10}}>
            Today: {formatDuration(today, durationFormat)} · This week: {formatDuration(week, durationFormat)}
        </Typography>
    );
};
