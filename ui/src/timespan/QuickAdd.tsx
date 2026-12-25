import * as React from 'react';
import {useMutation, useQuery} from '@apollo/client';
import moment from 'moment-timezone';
import {Chip, Paper, Typography} from '@mui/material';
import PlayArrow from '@mui/icons-material/PlayArrow';
import {useSnackbar} from 'notistack';
import * as gqlTimeSpan from '../gql/timeSpan';
import * as gqlTag from '../gql/tags';
import {
    RecentTimeSpansQuery,
    RecentTimeSpansQueryVariables,
    StartTimerMutation,
    StartTimerMutationVariables,
    TagsQuery,
} from '../gql/__generated__';
import {inUserTz} from './timeutils';
import {QUICK_ADD_WINDOW, QuickAddSet, topTagSets} from './quickadd';

export const QuickAdd: React.FC = () => {
    const recentResult = useQuery<RecentTimeSpansQuery, RecentTimeSpansQueryVariables>(gqlTimeSpan.RecentTimeSpans, {
        variables: {cursor: {pageSize: QUICK_ADD_WINDOW}},
        fetchPolicy: 'cache-and-network',
    });
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const [startTimer] = useMutation<StartTimerMutation, StartTimerMutationVariables>(gqlTimeSpan.StartTimer, {
        refetchQueries: [{query: gqlTimeSpan.Trackers}, 'TimeSpanTotals'],
    });
    const {enqueueSnackbar} = useSnackbar();
    const [starting, setStarting] = React.useState(false);
    const startingRef = React.useRef(false);

    const sets = React.useMemo(() => {
        if (
            recentResult.error ||
            recentResult.loading ||
            !recentResult.data ||
            recentResult.data.timeSpans == null ||
            tagsResult.error ||
            tagsResult.loading ||
            !tagsResult.data ||
            tagsResult.data.tags == null
        ) {
            return [];
        }
        return topTagSets(recentResult.data.timeSpans.timeSpans, new Set(tagsResult.data.tags.map((tag) => tag.key)));
    }, [recentResult, tagsResult]);

    const start = (set: QuickAddSet) => {
        if (startingRef.current) {
            return;
        }
        startingRef.current = true;
        setStarting(true);
        startTimer({variables: {start: inUserTz(moment()).format(), tags: set.tags, note: ''}})
            .then(() => enqueueSnackbar('tracker started', {variant: 'success'}))
            .catch(() => enqueueSnackbar('failed to start tracker', {variant: 'error'}))
            .finally(() => {
                startingRef.current = false;
                setStarting(false);
            });
    };

    if (sets.length === 0) {
        return null;
    }

    return (
        <Paper style={{padding: '6px 10px', marginTop: 10, display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 4}}>
            <Typography variant="caption">Quick start</Typography>
            {sets.map((set) => (
                <Chip
                    key={set.key}
                    variant="outlined"
                    icon={<PlayArrow />}
                    label={set.label}
                    title={set.label}
                    aria-label={`Start ${set.label}`}
                    onClick={() => start(set)}
                    disabled={starting}
                    sx={{
                        maxWidth: '100%',
                        height: 'auto',
                        '& .MuiChip-label': {whiteSpace: 'normal', wordBreak: 'break-word', py: 0.5},
                    }}
                />
            ))}
        </Paper>
    );
};
