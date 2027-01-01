import * as React from 'react';
import makeStyles from '@mui/styles/makeStyles';
import {Button, Paper, Typography} from '@mui/material';
import {Link} from 'react-router';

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
}));

export const ApiTokensCard: React.FC = () => {
    const classes = useStyles();
    return (
        <Paper elevation={1} className={classes.root}>
            <Typography variant="h5" component="h2" gutterBottom>
                API tokens
            </Typography>
            <Typography variant="body2" color="textSecondary" gutterBottom>
                Create and revoke long-lived tokens for scripts and services.
            </Typography>
            <Button variant="outlined" color="primary" component={Link} to="/user/devices">
                Manage API tokens
            </Button>
        </Paper>
    );
};
