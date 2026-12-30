import * as React from 'react';
import {useMutation, useQuery} from '@apollo/client';
import moment from 'moment-timezone';
import {Box, Chip, IconButton, Menu, MenuItem, Paper, Tooltip, Typography} from '@mui/material';
import PlayArrow from '@mui/icons-material/PlayArrow';
import PushPin from '@mui/icons-material/PushPin';
import PushPinOutlined from '@mui/icons-material/PushPinOutlined';
import {useSnackbar} from 'notistack';
import * as gqlTimeSpan from '../gql/timeSpan';
import * as gqlTag from '../gql/tags';
import * as gqlQuickAdd from '../gql/quickAdd';
import {
    PinQuickStartMutation,
    PinQuickStartMutationVariables,
    QuickAddTagSetsQuery,
    QuickStartPinsQuery,
    RecentTimeSpansQuery,
    RecentTimeSpansQueryVariables,
    StartTimerMutation,
    StartTimerMutationVariables,
    TagsQuery,
    UnpinQuickStartMutation,
    UnpinQuickStartMutationVariables,
} from '../gql/__generated__';
import {InputTag} from '../tag/tagSelectorEntry';
import {inUserTz} from './timeutils';
import {QUICK_ADD_WINDOW, QuickAddSet, topTagSets} from './quickadd';
import {hidePinned, visiblePins} from './quickStartPins';
import {toCustomItems, visibleCustomItems} from './customQuickAdd';
import {useProfile} from '../provider/profile';
import {handleError} from '../utils/errors';

export const QuickAdd: React.FC = () => {
    const {active} = useProfile();
    const recentResult = useQuery<RecentTimeSpansQuery, RecentTimeSpansQueryVariables>(gqlTimeSpan.RecentTimeSpans, {
        variables: {cursor: {pageSize: QUICK_ADD_WINDOW}},
        fetchPolicy: 'cache-and-network',
    });
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const customResult = useQuery<QuickAddTagSetsQuery>(gqlQuickAdd.QuickAddTagSets, {fetchPolicy: 'cache-and-network'});
    const pinsResult = useQuery<QuickStartPinsQuery>(gqlQuickAdd.QuickStartPins, {fetchPolicy: 'cache-and-network'});
    const [startTimer] = useMutation<StartTimerMutation, StartTimerMutationVariables>(gqlTimeSpan.StartTimer, {
        refetchQueries: [{query: gqlTimeSpan.Trackers}, 'TimeSpanTotals'],
    });
    const [pinQuickStart] = useMutation<PinQuickStartMutation, PinQuickStartMutationVariables>(gqlQuickAdd.PinQuickStart, {
        refetchQueries: [{query: gqlQuickAdd.QuickStartPins}],
    });
    const [unpinQuickStart] = useMutation<UnpinQuickStartMutation, UnpinQuickStartMutationVariables>(
        gqlQuickAdd.UnpinQuickStart,
        {refetchQueries: [{query: gqlQuickAdd.QuickStartPins}]}
    );
    const {enqueueSnackbar} = useSnackbar();
    const [starting, setStarting] = React.useState(false);
    const startingRef = React.useRef(false);
    const [pinMenu, setPinMenu] = React.useState<{anchor: HTMLElement; tags: InputTag[]} | null>(null);

    const knownKeys = React.useMemo(() => {
        if (tagsResult.error || tagsResult.loading || !tagsResult.data || tagsResult.data.tags == null) {
            return null;
        }
        return new Set(tagsResult.data.tags.map((tag) => tag.key));
    }, [tagsResult]);

    const sets = React.useMemo(() => {
        if (
            recentResult.error ||
            recentResult.loading ||
            !recentResult.data ||
            recentResult.data.timeSpans == null ||
            knownKeys === null
        ) {
            return [];
        }
        return topTagSets(recentResult.data.timeSpans.timeSpans, knownKeys);
    }, [recentResult, knownKeys]);

    const pins = React.useMemo(() => {
        if (
            pinsResult.error ||
            pinsResult.loading ||
            !pinsResult.data ||
            pinsResult.data.quickStartPins == null ||
            knownKeys === null
        ) {
            return [];
        }
        return visiblePins(pinsResult.data.quickStartPins, knownKeys);
    }, [pinsResult, knownKeys]);

    const custom = React.useMemo(() => {
        if (
            customResult.error ||
            customResult.loading ||
            !customResult.data ||
            customResult.data.quickAddTagSets == null ||
            knownKeys === null
        ) {
            return [];
        }
        return visibleCustomItems(toCustomItems(customResult.data.quickAddTagSets, knownKeys));
    }, [customResult, knownKeys]);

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

    const pin = (tags: InputTag[], global: boolean) => {
        setPinMenu(null);
        pinQuickStart({variables: {tags, global}})
            .then(() => enqueueSnackbar('pinned', {variant: 'success'}))
            .catch(handleError('Pin Quick Start', enqueueSnackbar));
    };

    const unpin = (id: number) => {
        unpinQuickStart({variables: {id}})
            .then(() => enqueueSnackbar('unpinned', {variant: 'success'}))
            .catch(handleError('Unpin Quick Start', enqueueSnackbar));
    };

    const autoSets = React.useMemo(() => hidePinned(sets, pins), [sets, pins]);

    if (active === 'all' || (pins.length === 0 && autoSets.length === 0 && custom.length === 0)) {
        return null;
    }

    const chipStyle = {
        maxWidth: '100%',
        height: 'auto',
        '& .MuiChip-label': {whiteSpace: 'normal', wordBreak: 'break-word', py: 0.5},
    };

    const autoChips = (
        <>
            <Typography variant="caption">Quick start</Typography>
            {pins.map((pinItem) => (
                <Tooltip key={`pin-${pinItem.id}`} title={pinItem.global ? 'Pinned to all profiles' : 'Pinned to this profile'}>
                    <Chip
                        variant="filled"
                        icon={<PushPin />}
                        deleteIcon={<PushPinOutlined aria-label={`Unpin ${pinItem.label}`} />}
                        label={pinItem.label}
                        title={pinItem.label}
                        aria-label={`Start ${pinItem.label}`}
                        onClick={() => start(pinItem.tags)}
                        onDelete={() => unpin(pinItem.id)}
                        disabled={starting}
                        sx={chipStyle}
                    />
                </Tooltip>
            ))}
            {autoSets.map((set: QuickAddSet) => (
                <Box key={set.key} sx={{display: 'inline-flex', alignItems: 'center'}}>
                    <Chip
                        variant="outlined"
                        icon={<PlayArrow />}
                        label={set.label}
                        title={set.label}
                        aria-label={`Start ${set.label}`}
                        onClick={() => start(set.tags)}
                        disabled={starting}
                        sx={chipStyle}
                    />
                    <IconButton
                        size="small"
                        aria-label={`Pin ${set.label}`}
                        title={`Pin ${set.label}`}
                        onClick={(e: React.MouseEvent<HTMLElement>) => setPinMenu({anchor: e.currentTarget, tags: set.tags})}
                        disabled={starting}>
                        <PushPinOutlined fontSize="small" />
                    </IconButton>
                </Box>
            ))}
            <Menu
                aria-haspopup="true"
                anchorEl={pinMenu?.anchor ?? null}
                open={pinMenu !== null}
                onClose={() => setPinMenu(null)}>
                <MenuItem onClick={() => pinMenu && pin(pinMenu.tags, false)}>Pin to this profile</MenuItem>
                <MenuItem onClick={() => pinMenu && pin(pinMenu.tags, true)}>Pin to all profiles</MenuItem>
            </Menu>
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
                {pins.length > 0 || autoSets.length > 0 ? <Box style={columnStyle}>{autoChips}</Box> : null}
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
                                sx={chipStyle}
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
