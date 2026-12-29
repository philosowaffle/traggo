import * as React from 'react';
import Paper from '@mui/material/Paper';
import {useMutation, useQuery} from '@apollo/client';
import {CenteredSpinner} from '../common/CenteredSpinner';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import DoneIcon from '@mui/icons-material/Done';
import CloseIcon from '@mui/icons-material/Close';
import IconButton from '@mui/material/IconButton';
import {useSnackbar} from 'notistack';
import * as gqlDashboard from '../gql/dashboard';
import {TextField, Typography} from '@mui/material';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import {
    DashboardScope,
    DashboardsQuery,
    RemoveDashboardMutation,
    RemoveDashboardMutationVariables,
    UpdateDashboardMutation,
    UpdateDashboardMutationVariables,
} from '../gql/__generated__';
import {AddDashboardDialog} from './AddDashboardDialog';
import makeStyles from '@mui/styles/makeStyles';
import {ConfirmDialog} from '../common/ConfirmDialog';
import {useProfile} from '../provider/profile';
import {ChooseProfile} from '../common/ChooseProfile';
import {DashboardScopeValue, ScopeSelector, scopeValueFromDashboard, toInputDashboardScope} from './ScopeSelector';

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
        textAlign: 'center',
        maxWidth: 800,
        margin: '0 auto',
    },
}));

interface EditState {
    id: number;
    name: string;
    scope: DashboardScopeValue;
}

export const DashboardsPage = () => {
    const classes = useStyles();
    const {active, profiles} = useProfile();
    const activeProfileId = typeof active === 'number' ? active : undefined;
    const {loading, data} = useQuery<DashboardsQuery>(gqlDashboard.Dashboards);
    const [addDashboard, setAddDashboard] = React.useState(false);
    const [removeDashboardConfirm, setRemoveDashboardConfirm] = React.useState<false | [number, string]>(false);
    const refetch = {refetchQueries: [{query: gqlDashboard.Dashboards}]};
    const {enqueueSnackbar} = useSnackbar();
    const [removeDashboard] = useMutation<RemoveDashboardMutation, RemoveDashboardMutationVariables>(
        gqlDashboard.RemoveDashboard,
        refetch
    );
    const [editing, setEditing] = React.useState<EditState | null>(null);
    const [updateDashboard] = useMutation<UpdateDashboardMutation, UpdateDashboardMutationVariables>(
        gqlDashboard.UpdateDashboard,
        refetch
    );
    if (active === 'all') {
        return <ChooseProfile />;
    }
    if (loading || !data || !data.dashboards) {
        return <CenteredSpinner />;
    }
    const onClickDelete = () => {
        if (removeDashboardConfirm) {
            removeDashboard({variables: {id: removeDashboardConfirm[0]}}).then(() =>
                enqueueSnackbar('dashboard deleted', {variant: 'success'})
            );
        }
    };

    const dashboards = data.dashboards.map((dashboard) => {
        const onClickSubmit = () => {
            if (!editing) {
                return;
            }
            setEditing(null);
            updateDashboard({
                variables: {
                    id: editing.id,
                    name: editing.name,
                    scope: toInputDashboardScope(editing.scope),
                },
            }).then(() => enqueueSnackbar('dashboard edited', {variant: 'success'}));
        };
        const isEdited = editing?.id === dashboard.id;
        const isGlobal = dashboard.scope !== DashboardScope.Profile;
        const emptyChosen = dashboard.scope === DashboardScope.ChosenProfiles && dashboard.scopeProfileIds.length === 0;
        return (
            <TableRow key={dashboard.id}>
                <TableCell>{dashboard.id}</TableCell>
                <TableCell>
                    {isEdited && editing ? (
                        <>
                            <TextField
                                value={editing.name}
                                onChange={(e) => setEditing({...editing, name: e.target.value})}
                                onKeyDown={(e) => {
                                    if (e.key === 'Enter') {
                                        onClickSubmit();
                                    }
                                }}
                                onSubmit={onClickSubmit}
                            />
                            <ScopeSelector
                                value={editing.scope}
                                onChange={(scope) => setEditing({...editing, scope})}
                                profiles={profiles}
                                activeProfileId={activeProfileId}
                            />
                        </>
                    ) : (
                        <>
                            {dashboard.name}
                            {isGlobal ? <Chip label="Global" size="small" style={{marginLeft: 8}} /> : null}
                            {emptyChosen ? (
                                <Typography variant="body2" color="error">
                                    No profiles selected — counts nothing
                                </Typography>
                            ) : null}
                        </>
                    )}
                </TableCell>
                <TableCell align="right">
                    {isEdited ? (
                        <>
                            <IconButton onClick={onClickSubmit} title="Save" size="large">
                                <DoneIcon />
                            </IconButton>
                            <IconButton onClick={() => setEditing(null)} title="Cancel" size="large">
                                <CloseIcon />
                            </IconButton>
                        </>
                    ) : (
                        <>
                            <IconButton
                                onClick={() =>
                                    setEditing({
                                        id: dashboard.id,
                                        name: dashboard.name,
                                        scope: scopeValueFromDashboard(dashboard, activeProfileId),
                                    })
                                }
                                title="Edit"
                                size="large">
                                <EditIcon />
                            </IconButton>
                            <IconButton
                                onClick={() => setRemoveDashboardConfirm([dashboard.id, dashboard.name])}
                                title="Delete"
                                size="large">
                                <DeleteIcon />
                            </IconButton>
                        </>
                    )}
                </TableCell>
            </TableRow>
        );
    });

    const removeTarget = removeDashboardConfirm
        ? data.dashboards.find((dashboard) => dashboard.id === removeDashboardConfirm[0])
        : undefined;
    const removeIsGlobal = removeTarget ? removeTarget.scope !== DashboardScope.Profile : false;

    return (
        <Paper elevation={1} square={true} className={classes.root}>
            <Button
                color={'primary'}
                variant={'outlined'}
                size="small"
                onClick={() => setAddDashboard(true)}
                fullWidth
                style={{marginBottom: 10}}>
                Create Dashboard
            </Button>
            {addDashboard && <AddDashboardDialog open={true} close={() => setAddDashboard(false)} />}
            <Table>
                <TableHead>
                    <TableRow>
                        <TableCell>ID</TableCell>
                        <TableCell>Name</TableCell>
                        <TableCell style={{width: 150}} />
                    </TableRow>
                </TableHead>
                <TableBody>{dashboards}</TableBody>
            </Table>
            {removeDashboardConfirm ? (
                <ConfirmDialog
                    title={`Delete Dashboard ${removeDashboardConfirm[1]}`}
                    fClose={() => setRemoveDashboardConfirm(false)}
                    fOnSubmit={onClickDelete}>
                    {removeIsGlobal ? (
                        <>
                            <b>This operation cannot be undone.</b> This deletes the dashboard for all profiles and removes all
                            its dashboard entries.
                        </>
                    ) : (
                        <>
                            <b>This operation cannot be undone.</b> Deleting the dashboard will remove all its dashboard entries.
                        </>
                    )}
                </ConfirmDialog>
            ) : null}
        </Paper>
    );
};
