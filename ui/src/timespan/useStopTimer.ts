import {useMutation} from '@apollo/client';
import * as gqlTimeSpan from '../gql/timeSpan';
import {StopTimerMutation, StopTimerMutationVariables} from '../gql/__generated__';
import {addTimeSpanToCache, removeFromTrackersCache} from '../gql/utils';

export const useStopTimer = () =>
    useMutation<StopTimerMutation, StopTimerMutationVariables>(gqlTimeSpan.StopTimer, {
        refetchQueries: ['TimeSpanTotals', 'RecentTimeSpans'],
        update: (cache, {data}) => {
            if (!data || !data.stopTimeSpan) {
                return;
            }
            removeFromTrackersCache(cache, data);
            addTimeSpanToCache(cache, data.stopTimeSpan);
        },
    });
