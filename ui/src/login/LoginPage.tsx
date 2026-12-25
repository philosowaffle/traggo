import * as React from 'react';
import Typography from '@mui/material/Typography';
import Grid from '@mui/material/Grid';
import {LoginForm} from './LoginForm';
import Link from '@mui/material/Link';
import {DefaultPaper} from '../common/DefaultPaper';
import * as gqlVersion from '../gql/version';
import {useQuery} from '@apollo/client';
import {VersionQuery} from '../gql/__generated__';
import makeStyles from '@mui/styles/makeStyles';
import Alert from '@mui/material/Alert';
import {useSessionExpired} from '../provider/ApolloProvider';

const useStyles = makeStyles(() => ({
    footerLink: {
        margin: '0 2px',
    },
}));

export const LoginPage = () => {
    const classes = useStyles();
    const {expired} = useSessionExpired();
    const {data: {version = gqlVersion.VersionDefault.version} = gqlVersion.VersionDefault} = useQuery<VersionQuery>(
        gqlVersion.Version
    );
    return (
        <Grid container={true} direction="row" alignItems="center" justifyContent="center" style={{height: '95%'}}>
            <Grid item>
                <DefaultPaper>
                    <Typography variant="h1" component="h1" gutterBottom={true}>
                        traggo
                    </Typography>
                    {expired && (
                        <Alert severity="warning" style={{marginBottom: 16}}>
                            Your session has expired. Please log in again.
                        </Alert>
                    )}
                    <LoginForm />
                </DefaultPaper>
            </Grid>
            <div style={{position: 'absolute', bottom: 10, display: 'flex'}}>
                <Typography variant="subtitle1" component="span" className={classes.footerLink}>
                    <Link href="https://github.com/philosowaffle/traggo">Source Code</Link>
                </Typography>
                <Typography variant="subtitle1" component="span" className={classes.footerLink}>
                    |
                </Typography>
                <Typography variant="subtitle1" component="span" className={classes.footerLink}>
                    <Link href="https://github.com/philosowaffle/traggo/issues">Bug Tracker</Link>
                </Typography>
                <Typography variant="subtitle1" component="span" className={classes.footerLink}>
                    |
                </Typography>
                <Typography variant="subtitle1" component="span" className={classes.footerLink}>
                    {version.name}@{version.commit.slice(0, 8)}
                </Typography>
            </div>
        </Grid>
    );
};
