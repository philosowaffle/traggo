import * as React from 'react';
import {useQuery} from '@apollo/client';
import {matchPath, useLocation} from 'react-router';
import moment from 'moment';
import {useSnackbar} from 'notistack';
import makeStyles from '@mui/styles/makeStyles';
import IconButton from '@mui/material/IconButton';
import Typography from '@mui/material/Typography';
import StopIcon from '@mui/icons-material/Stop';
import * as gqlTimeSpan from '../gql/timeSpan';
import {TrackersQuery} from '../gql/__generated__';
import {Tracker} from '../gql/types';
import {useInterval} from '../utils/hooks';
import {handleError} from '../utils/errors';
import {inUserTz} from '../timespan/timeutils';
import {useStopTimer} from '../timespan/useStopTimer';
import {
    DEFAULT_TITLE,
    buildTabTitle,
    elapsedSeconds,
    formatElapsedClock,
    selectPrimaryTimer,
    tagLabels,
} from '../timespan/activeTimer';

const useStyles = makeStyles((theme) => ({
    root: {
        display: 'flex',
        alignItems: 'center',
        minWidth: 0,
    },
    elapsed: {
        marginLeft: theme.spacing(0.5),
    },
    tags: {
        marginLeft: theme.spacing(1),
        maxWidth: 240,
        overflow: 'hidden',
        textOverflow: 'ellipsis',
        [theme.breakpoints.down('sm')]: {
            display: 'none',
        },
    },
    more: {
        marginLeft: theme.spacing(1),
    },
}));

const RunningTimer: React.FC<{timer: Tracker; others: number; showWidget: boolean}> = ({timer, others, showWidget}) => {
    const classes = useStyles();
    const {enqueueSnackbar} = useSnackbar();
    const [now, setNow] = React.useState(moment());
    useInterval(() => setNow(moment()), 1000);

    const elapsed = formatElapsedClock(elapsedSeconds(timer.start, now));
    const labels = React.useMemo(() => tagLabels(timer.tags), [timer.tags]);

    React.useEffect(() => {
        document.title = buildTabTitle(elapsed, labels, others);
    }, [elapsed, labels, others]);

    React.useEffect(() => {
        return () => {
            document.title = DEFAULT_TITLE;
        };
    }, []);

    const [stopTimer, {loading}] = useStopTimer();

    const handleStop = () => {
        stopTimer({variables: {id: timer.id, end: inUserTz(moment()).format()}}).catch(handleError('Stop', enqueueSnackbar));
    };

    if (!showWidget) {
        return null;
    }

    return (
        <div className={classes.root} data-testid="active-timer">
            <IconButton aria-label="Stop timer" color="inherit" disabled={loading} onClick={handleStop} size="large">
                <StopIcon />
            </IconButton>
            <Typography variant="body1" color="inherit" noWrap className={classes.elapsed} data-testid="active-timer-elapsed">
                {elapsed}
            </Typography>
            {labels.length > 0 ? (
                <Typography
                    variant="body2"
                    color="inherit"
                    noWrap
                    className={classes.tags}
                    title={labels.join(' · ')}
                    data-testid="active-timer-tags">
                    {labels.join(' · ')}
                </Typography>
            ) : null}
            {others > 0 ? (
                <Typography variant="body2" color="inherit" noWrap className={classes.more} data-testid="active-timer-more">
                    {`+${others}`}
                </Typography>
            ) : null}
        </div>
    );
};

export const ActiveTimerIndicator: React.FC = () => {
    const {data, error, refetch} = useQuery<TrackersQuery>(gqlTimeSpan.Trackers);
    const location = useLocation();
    const timers = error ? [] : data?.timers || [];
    const {primary, others} = selectPrimaryTimer(timers);
    const onTimesheet = !!(
        matchPath('/timesheet/list', location.pathname) || matchPath('/timesheet/calendar', location.pathname)
    );

    React.useEffect(() => {
        const onFocus = () => {
            refetch().catch(() => undefined);
        };
        window.addEventListener('focus', onFocus);
        return () => window.removeEventListener('focus', onFocus);
    }, [refetch]);

    React.useEffect(() => {
        if (primary === null) {
            document.title = DEFAULT_TITLE;
        }
    }, [primary]);

    if (primary === null) {
        return null;
    }

    return <RunningTimer key={primary.id} timer={primary} others={others} showWidget={!onTimesheet} />;
};
