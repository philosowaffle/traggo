import * as React from 'react';
import Paper from '@mui/material/Paper';
import Typography from '@mui/material/Typography';
import makeStyles from '@mui/styles/makeStyles';

const useStyles = makeStyles((theme) => ({
    root: {
        padding: theme.spacing(3),
        textAlign: 'center',
        maxWidth: 600,
        margin: '40px auto',
    },
}));

export const ChooseProfile: React.FC = () => {
    const classes = useStyles();
    return (
        <Paper elevation={1} className={classes.root}>
            <Typography variant="h6">Choose a profile</Typography>
            <Typography variant="body2" color="text.secondary">
                Select a profile from the sidebar to see this page.
            </Typography>
        </Paper>
    );
};
