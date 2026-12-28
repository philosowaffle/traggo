import * as React from 'react';
import makeStyles from '@mui/styles/makeStyles';
import {Button, Paper, TextField, Typography} from '@mui/material';
import {useSnackbar} from 'notistack';
import moment from 'moment';
import {useProfile} from '../provider/profile';
import {profileHeaders} from '../provider/profileHeader';
import {buildExportUrl, ExportFormat, filenameFromDisposition, validateRange} from './exportUrl';

const useStyles = makeStyles((theme) => ({
    root: {
        paddingLeft: theme.spacing(2),
        paddingRight: theme.spacing(2),
        [theme.breakpoints.up('sm')]: {
            paddingLeft: theme.spacing(3),
            paddingRight: theme.spacing(3),
        },
        paddingTop: theme.spacing(3),
        paddingBottom: theme.spacing(3),
        maxWidth: 500,
        margin: '16px auto 0',
    },
    field: {
        marginTop: theme.spacing(2),
    },
    actions: {
        marginTop: theme.spacing(2),
    },
}));

export const ExportCard: React.FC = () => {
    const classes = useStyles();
    const {enqueueSnackbar} = useSnackbar();
    const {active, profiles} = useProfile();
    const [from, setFrom] = React.useState(() => moment().startOf('month').format('YYYY-MM-DD'));
    const [to, setTo] = React.useState(() => moment().format('YYYY-MM-DD'));
    const [format, setFormat] = React.useState<ExportFormat>('csv');
    const [downloading, setDownloading] = React.useState(false);

    const profileLabel =
        active === 'all' ? 'All profiles' : (profiles.find((profile) => profile.id === active)?.name ?? `#${active}`);

    const download = async () => {
        const rangeError = validateRange(from, to);
        if (rangeError) {
            enqueueSnackbar(rangeError, {variant: 'warning'});
            return;
        }
        setDownloading(true);
        try {
            const response = await fetch(buildExportUrl({format, from, to}), {
                credentials: 'same-origin',
                headers: profileHeaders(active),
            });
            if (!response.ok) {
                const message = (await response.text()).trim();
                enqueueSnackbar(`Export failed: ${message || response.statusText}`, {variant: 'warning'});
                return;
            }
            const blob = await response.blob();
            const fallback = `traggo-timespans-${from}_${to}.${format}`;
            const filename = filenameFromDisposition(response.headers.get('Content-Disposition') || '', fallback);
            const url = URL.createObjectURL(blob);
            const link = document.createElement('a');
            link.href = url;
            link.download = filename;
            document.body.appendChild(link);
            link.click();
            link.remove();
            URL.revokeObjectURL(url);
        } catch (error) {
            enqueueSnackbar(`Export failed: ${error instanceof Error ? error.message : String(error)}`, {
                variant: 'warning',
            });
        } finally {
            setDownloading(false);
        }
    };

    return (
        <Paper elevation={1} className={classes.root}>
            <Typography variant="h5" component="h2" gutterBottom>
                Export time spans
            </Typography>
            <Typography variant="body2" color="textSecondary">
                Exports the active profile ({profileLabel}). Spans overlapping the range are included in full. Running timers have
                an empty end and duration.
            </Typography>
            <TextField
                label="From"
                type="date"
                fullWidth
                margin="normal"
                InputLabelProps={{shrink: true}}
                value={from}
                onChange={(e) => setFrom(e.target.value)}
            />
            <TextField
                label="To"
                type="date"
                fullWidth
                margin="normal"
                InputLabelProps={{shrink: true}}
                value={to}
                onChange={(e) => setTo(e.target.value)}
            />
            <TextField
                select
                SelectProps={{native: true}}
                label="Format"
                fullWidth
                margin="normal"
                inputProps={{'data-testid': 'export-format'}}
                value={format}
                onChange={(e) => setFormat(e.target.value as ExportFormat)}>
                <option value="csv">CSV</option>
                <option value="json">JSON</option>
            </TextField>
            <div className={classes.actions}>
                <Button variant="contained" color="primary" onClick={download} disabled={downloading}>
                    Download
                </Button>
            </div>
        </Paper>
    );
};
