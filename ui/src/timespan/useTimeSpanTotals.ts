import * as React from 'react';
import moment from 'moment-timezone';
import {useQuery} from '@apollo/client';
import * as gqlTimeSpan from '../gql/timeSpan';
import {TimeSpanTotalsQuery, TimeSpanTotalsQueryVariables, TrackersQuery} from '../gql/__generated__';
import {Tracker} from '../gql/types';
import {runningSeconds, toRangeInput, TotalsRange} from './totals';
import {ProfileSelection, useProfile} from '../provider/profile';

export const filterTimersForProfile = (timers: Tracker[], active: ProfileSelection): Tracker[] => {
    if (active === 'all') {
        return timers;
    }
    return timers.filter((timer) => timer.profileId === active);
};

export const useTimeSpanTotals = (ranges: TotalsRange[], now: moment.Moment): Array<number | null> => {
    const {active} = useProfile();
    const rangesKey = ranges.map((range) => `${range.start.format()}|${range.end.format()}`).join(',');
    const variables = React.useMemo<TimeSpanTotalsQueryVariables>(
        () => ({ranges: ranges.map(toRangeInput)}),
        // eslint-disable-next-line react-hooks/exhaustive-deps
        [rangesKey]
    );
    const {data, previousData} = useQuery<TimeSpanTotalsQuery, TimeSpanTotalsQueryVariables>(gqlTimeSpan.TimeSpanTotals, {
        variables,
        skip: ranges.length === 0,
        fetchPolicy: 'cache-and-network',
    });
    const trackersResult = useQuery<TrackersQuery>(gqlTimeSpan.Trackers);
    const timers = filterTimersForProfile(trackersResult.data?.timers ?? [], active);
    const serverTotals = data?.timeSpanTotals ?? previousData?.timeSpanTotals;
    return ranges.map((range, index) => {
        const server = serverTotals?.[index];
        if (server === undefined || server === null) {
            return null;
        }
        return server.timeSpendInSeconds + runningSeconds(range, timers, now);
    });
};
