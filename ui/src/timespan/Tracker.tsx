import * as React from 'react';
import {TagSelectorEntry} from '../tag/tagSelectorEntry';
import {TagSelector} from '../tag/TagSelector';
import moment from 'moment-timezone';
import {Button, Divider} from '@mui/material';
import {MoreVert} from '@mui/icons-material';
import IconButton from '@mui/material/IconButton';
import Paper from '@mui/material/Paper';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import ClickAwayListener from '@mui/material/ClickAwayListener';
import {DateTimeSelector} from '../common/DateTimeSelector';
import {useMutation} from '@apollo/client';
import * as gqlTimeSpan from '../gql/timeSpan';
import * as gqlQuickAdd from '../gql/quickAdd';
import {
    StartTimerMutation,
    StartTimerMutationVariables,
    InputTimeSpanTag,
    AddTimeSpanMutation,
    AddTimeSpanMutationVariables,
    PinQuickStartMutation,
    PinQuickStartMutationVariables,
} from '../gql/__generated__';
import {handleError} from '../utils/errors';
import {useSnackbar} from 'notistack';
import {inUserTz} from './timeutils';
import {addTimeSpanToCache} from '../gql/utils';

enum Type {
    Tracker,
    Manual,
}

export const calcShowDate = (from: moment.Moment, to: moment.Moment) => {
    const fromString = from.format('YYYYMMDD');
    return fromString !== to.format('YYYYMMDD') || moment().format('YYYYMMDD') !== fromString;
};

interface TrackerProps {
    onSelectedEntriesChanged: (entries: TagSelectorEntry[]) => void;
    selectedEntries: TagSelectorEntry[];
}

export const Tracker: React.FC<TrackerProps> = ({selectedEntries, onSelectedEntriesChanged: setSelectedEntries}) => {
    const [openMenu, setOpenMenu] = React.useState<null | HTMLElement>(null);
    const [type, setType] = React.useState<Type>(Type.Tracker);
    const [from, setFrom] = React.useState<moment.Moment>(moment().subtract(15, 'minute'));
    const [to, setTo] = React.useState<moment.Moment>(moment());
    const [showDate, setShowDate] = React.useState(false);
    const [startTimer] = useMutation<StartTimerMutation, StartTimerMutationVariables>(gqlTimeSpan.StartTimer, {
        refetchQueries: [{query: gqlTimeSpan.Trackers}, 'TimeSpanTotals'],
    });
    const [addTimeSpan] = useMutation<AddTimeSpanMutation, AddTimeSpanMutationVariables>(gqlTimeSpan.AddTimeSpan, {
        refetchQueries: ['TimeSpanTotals', 'RecentTimeSpans'],
        update: (cache, {data}) => {
            if (!data || !data.createTimeSpan) {
                return;
            }
            addTimeSpanToCache(cache, data.createTimeSpan);
        },
    });
    const [pinQuickStart] = useMutation<PinQuickStartMutation, PinQuickStartMutationVariables>(gqlQuickAdd.PinQuickStart, {
        refetchQueries: [{query: gqlQuickAdd.QuickStartPins}],
    });
    const {enqueueSnackbar} = useSnackbar();

    React.useEffect(() => {
        const handle = window.setInterval(() => {
            setShowDate(calcShowDate(from, to));
        }, 10000);
        return () => clearInterval(handle);
    }, [showDate, from, to]);

    const pinSelection = (global: boolean) => {
        setOpenMenu(null);
        const tags = selectedEntries.map((entry: TagSelectorEntry): InputTimeSpanTag => ({
            key: entry.tag.key,
            value: entry.value,
        }));
        pinQuickStart({variables: {tags, global}})
            .then(() => enqueueSnackbar('pinned', {variant: 'success'}))
            .catch(handleError('Pin Quick Start', enqueueSnackbar));
    };

    const submit = () => {
        const tags = selectedEntries.map((entry: TagSelectorEntry): InputTimeSpanTag => ({
            key: entry.tag.key,
            value: entry.value,
        }));
        if (type === Type.Tracker) {
            startTimer({variables: {start: inUserTz(moment()).format(), tags, note: ''}}).then(() => {
                setSelectedEntries([]);
                enqueueSnackbar('tracker started', {variant: 'success'});
            });
        } else {
            addTimeSpan({variables: {start: inUserTz(from).format(), end: inUserTz(to).format(), tags, note: ''}}).then(() => {
                setSelectedEntries([]);
                enqueueSnackbar('time span added', {variant: 'success'});
            });
        }
    };

    return (
        <ClickAwayListener onClickAway={() => setOpenMenu(null)}>
            <Paper style={{display: 'flex', alignItems: 'center', padding: '10px'}}>
                <div style={{flex: '1', marginRight: 10}}>
                    <TagSelector
                        selectedEntries={selectedEntries}
                        onSelectedEntriesChanged={setSelectedEntries}
                        onCtrlEnter={submit}
                        allowDuplicateKeys
                    />
                </div>
                {type === Type.Manual ? (
                    <div>
                        <DateTimeSelector
                            selectedDate={from}
                            onSelectDate={(newFrom) => {
                                if (!newFrom.isValid()) {
                                    return;
                                }
                                setFrom(newFrom);
                                if (moment(newFrom).isAfter(to)) {
                                    const newTo = moment(newFrom).add(15, 'minute');
                                    setTo(newTo);
                                    setShowDate(calcShowDate(newFrom, newTo));
                                } else {
                                    setShowDate(calcShowDate(newFrom, to));
                                }
                            }}
                            showDate={showDate}
                            label="start"
                        />
                        <DateTimeSelector
                            selectedDate={to}
                            onSelectDate={(newTo) => {
                                if (!newTo.isValid()) {
                                    return;
                                }
                                setTo(newTo);
                                if (moment(newTo).isBefore(from)) {
                                    const newFrom = moment(newTo).subtract(15, 'minute');
                                    setFrom(newFrom);
                                    setShowDate(calcShowDate(newFrom, newTo));
                                } else {
                                    setShowDate(calcShowDate(from, newTo));
                                }
                            }}
                            showDate={showDate}
                            label="end"
                        />
                    </div>
                ) : null}
                <Button variant="text" style={{height: 50}} onClick={submit}>
                    {type === Type.Manual ? 'add' : 'start'}
                </Button>
                <IconButton onClick={(e: React.MouseEvent<HTMLElement>) => setOpenMenu(e.currentTarget)} size="large">
                    <MoreVert />
                </IconButton>
                <Menu aria-haspopup="true" anchorEl={openMenu} open={openMenu !== null}>
                    <MenuItem
                        selected={type === Type.Tracker}
                        onClick={() => {
                            setOpenMenu(null);
                            setType(Type.Tracker);
                        }}>
                        Tracker
                    </MenuItem>
                    <MenuItem
                        selected={type === Type.Manual}
                        onClick={() => {
                            setOpenMenu(null);
                            setType(Type.Manual);
                        }}>
                        Manual
                    </MenuItem>
                    <Divider />
                    <MenuItem disabled={selectedEntries.length === 0} onClick={() => pinSelection(false)}>
                        Pin to this profile
                    </MenuItem>
                    <MenuItem disabled={selectedEntries.length === 0} onClick={() => pinSelection(true)}>
                        Pin to all profiles
                    </MenuItem>
                </Menu>
            </Paper>
        </ClickAwayListener>
    );
};
