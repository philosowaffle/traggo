import * as React from 'react';
import {useMutation, useQuery} from '@apollo/client';
import moment from 'moment-timezone';
import {Box, Chip, Paper, Tooltip, Typography} from '@mui/material';
import PlayArrow from '@mui/icons-material/PlayArrow';
import {useSnackbar} from 'notistack';
import * as gqlTimeSpan from '../gql/timeSpan';
import * as gqlTag from '../gql/tags';
import * as gqlQuickAdd from '../gql/quickAdd';
import {
    QuickAddTagSetsQuery,
    RecentTimeSpansQuery,
    RecentTimeSpansQueryVariables,
    StartTimerMutation,
    StartTimerMutationVariables,
    TagsQuery,
} from '../gql/__generated__';
import {InputTag} from '../tag/tagSelectorEntry';
import {inUserTz} from './timeutils';
import {QUICK_ADD_WINDOW, QuickAddSet, topTagSets} from './quickadd';
import {toCustomItems, visibleCustomItems} from './customQuickAdd';
import {useProfile} from '../provider/profile';

export const QuickAdd: React.FC = () => {
    const {active} = useProfile();
    const recentResult = useQuery<RecentTimeSpansQuery, RecentTimeSpansQueryVariables>(gqlTimeSpan.RecentTimeSpans, {
        variables: {cursor: {pageSize: QUICK_ADD_WINDOW}},
        fetchPolicy: 'cache-and-network',
    });
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const customResult = useQuery<QuickAddTagSetsQuery>(gqlQuickAdd.QuickAddTagSets, {fetchPolicy: 'cache-and-network'});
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

    const custom = React.useMemo(() => {
        if (
            customResult.error ||
            customResult.loading ||
            !customResult.data ||
            customResult.data.quickAddTagSets == null ||
            tagsResult.error ||
            tagsResult.loading ||
            !tagsResult.data ||
            tagsResult.data.tags == null ||
            tagsResult.data.tags.length === 0
        ) {
            return [];
        }
        const knownKeys = new Set(tagsResult.data.tags.map((tag) => tag.key));
        return visibleCustomItems(toCustomItems(customResult.data.quickAddTagSets, knownKeys));
    }, [customResult, tagsResult]);

    const start = (tags: InputTag[]) => {
        if (startingRef.current) {
            return;
        }
        startingRef.current = true;
        setStarting(true);
        startTimer({variables: {start: inUserTz(moment()).format(), tags, note: ''}})
            .then(() => enqueueSnackbar('tracker started', {variant: 'success'}))
            .catch(() => enqueueSnackbar('failed to start tracker', {variant: 'error'}))
            .finally(() => {
                startingRef.current = false;
                setStarting(false);
            });
    };

    if (active === 'all' || (sets.length === 0 && custom.length === 0)) {
        return null;
    }

    const autoChips = (
        <>
            <Typography variant="caption">Quick start</Typography>
            {sets.map((set: QuickAddSet) => (
                <Chip
                    key={set.key}
                    variant="outlined"
                    icon={<PlayArrow />}
                    label={set.label}
                    title={set.label}
                    aria-label={`Start ${set.label}`}
                    onClick={() => start(set.tags)}
                    disabled={starting}
                    sx={{
                        maxWidth: '100%',
                        height: 'auto',
                        '& .MuiChip-label': {whiteSpace: 'normal', wordBreak: 'break-word', py: 0.5},
                    }}
                />
            ))}
        </>
    );

    if (custom.length === 0) {
        return (
            <Paper style={{padding: '6px 10px', marginTop: 10, display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 4}}>
                {autoChips}
            </Paper>
        );
    }

    const columnStyle: React.CSSProperties = {
        flex: '1 1 280px',
        minWidth: 0,
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'center',
        gap: 4,
    };

    return (
        <Paper style={{padding: '6px 10px', marginTop: 10}}>
            <Box style={{display: 'flex', flexWrap: 'wrap', gap: 8}}>
                {sets.length > 0 ? <Box style={columnStyle}>{autoChips}</Box> : null}
                <Box style={columnStyle}>
                    <Typography variant="caption">Custom</Typography>
                    {custom.map((item) => {
                        const chip = (
                            <Chip
                                variant="outlined"
                                icon={<PlayArrow />}
                                label={item.name}
                                aria-label={`Start ${item.name}: ${item.tagLabel}`}
                                onClick={() => start(item.tags)}
                                disabled={starting}
                                sx={{
                                    maxWidth: '100%',
                                    height: 'auto',
                                    '& .MuiChip-label': {whiteSpace: 'normal', wordBreak: 'break-word', py: 0.5},
                                }}
                            />
                        );
                        return (
                            <Tooltip key={item.id} title={item.tagLabel}>
                                {starting ? <span>{chip}</span> : chip}
                            </Tooltip>
                        );
                    })}
                </Box>
            </Box>
        </Paper>
    );
};
