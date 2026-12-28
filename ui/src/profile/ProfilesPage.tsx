import * as React from 'react';
import {useApolloClient, useMutation, useQuery} from '@apollo/client';
import Paper from '@mui/material/Paper';
import makeStyles from '@mui/styles/makeStyles';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import TextField from '@mui/material/TextField';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Select from '@mui/material/Select';
import MenuItem from '@mui/material/MenuItem';
import InputLabel from '@mui/material/InputLabel';
import FormControl from '@mui/material/FormControl';
import Radio from '@mui/material/Radio';
import RadioGroup from '@mui/material/RadioGroup';
import FormControlLabel from '@mui/material/FormControlLabel';
import Typography from '@mui/material/Typography';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import DoneIcon from '@mui/icons-material/Done';
import CloseIcon from '@mui/icons-material/Close';
import {useSnackbar} from 'notistack';
import * as gqlProfile from '../gql/profile';
import {
    CreateProfileMutation,
    CreateProfileMutationVariables,
    MoveProfileTimeSpansMutation,
    MoveProfileTimeSpansMutationVariables,
    ProfilesQuery,
    RemoveProfileMutation,
    RemoveProfileMutationVariables,
    UpdateProfileMutation,
    UpdateProfileMutationVariables,
} from '../gql/__generated__';
import {CenteredSpinner} from '../common/CenteredSpinner';
import {DialogCancelButton, DialogConfirmButton} from '../common/DialogButtons';
import {handleError} from '../utils/errors';
import {useProfile} from '../provider/profile';
import {useOidcInfo} from '../login/oidc';
import {MergeAccountDialog} from '../merge/MergeAccountDialog';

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
        maxWidth: 900,
        margin: '0 auto',
    },
}));

type DeleteTarget = {id: number; name: string; count: number};

export const ProfilesPage: React.FC = () => {
    const classes = useStyles();
    const {enqueueSnackbar} = useSnackbar();
    const client = useApolloClient();
    const oidc = useOidcInfo();
    const {active, switchTo} = useProfile();
    const {
        data,
        loading,
        refetch: refetchProfiles,
    } = useQuery<ProfilesQuery>(gqlProfile.Profiles, {
        fetchPolicy: 'network-only',
    });
    const [newName, setNewName] = React.useState('');
    const [editing, setEditing] = React.useState<{id: number; name: string} | null>(null);
    const [deleteTarget, setDeleteTarget] = React.useState<DeleteTarget | null>(null);
    const [deleteMode, setDeleteMode] = React.useState<'move' | 'delete'>('move');
    const [moveTargetId, setMoveTargetId] = React.useState<number | ''>('');
    const [mergeOpen, setMergeOpen] = React.useState(false);

    const refetch = {refetchQueries: [{query: gqlProfile.Profiles}]};
    const [createProfile] = useMutation<CreateProfileMutation, CreateProfileMutationVariables>(gqlProfile.CreateProfile, refetch);
    const [updateProfile] = useMutation<UpdateProfileMutation, UpdateProfileMutationVariables>(gqlProfile.UpdateProfile, refetch);
    const [removeProfile] = useMutation<RemoveProfileMutation, RemoveProfileMutationVariables>(gqlProfile.RemoveProfile, {
        refetchQueries: [{query: gqlProfile.Profiles}],
    });
    const [moveTimeSpans] = useMutation<MoveProfileTimeSpansMutation, MoveProfileTimeSpansMutationVariables>(
        gqlProfile.MoveProfileTimeSpans
    );

    if (loading || !data || !data.profiles) {
        return <CenteredSpinner />;
    }
    const profiles = data.profiles;

    const create = () => {
        createProfile({variables: {name: newName}})
            .then(() => {
                setNewName('');
                enqueueSnackbar('profile created', {variant: 'success'});
            })
            .catch(handleError('Create Profile', enqueueSnackbar));
    };

    const saveRename = () => {
        if (!editing) {
            return;
        }
        updateProfile({variables: {id: editing.id, name: editing.name}})
            .then(() => {
                setEditing(null);
                enqueueSnackbar('profile renamed', {variant: 'success'});
            })
            .catch(handleError('Rename Profile', enqueueSnackbar));
    };

    const afterDelete = (target: DeleteTarget) => {
        setDeleteTarget(null);
        enqueueSnackbar('profile deleted', {variant: 'success'});
        const remaining = profiles.filter((p) => p.id !== target.id);
        if ((active === target.id || active === 'all') && remaining.length > 0 && (active !== 'all' || remaining.length === 1)) {
            switchTo(remaining[0].id);
        } else {
            client.refetchQueries({include: 'active'}).catch(() => undefined);
        }
    };

    const prepareDelete = (profile: {id: number; name: string}) => {
        refetchProfiles()
            .then((result) => {
                const freshProfiles = result.data.profiles;
                const fresh = freshProfiles.find((p) => p.id === profile.id);
                if (!fresh) {
                    return;
                }
                const others = freshProfiles.filter((p) => p.id !== fresh.id);
                setDeleteMode(fresh.timeSpanCount > 0 ? 'move' : 'delete');
                setMoveTargetId(others.length ? others[0].id : '');
                setDeleteTarget({
                    id: fresh.id,
                    name: fresh.name,
                    count: fresh.timeSpanCount,
                });
            })
            .catch(handleError('Load Profile', enqueueSnackbar));
    };

    const confirmDelete = () => {
        if (!deleteTarget) {
            return;
        }
        const target = deleteTarget;
        if (deleteMode === 'move' && target.count > 0) {
            if (moveTargetId === '') {
                return;
            }
            moveTimeSpans({variables: {fromId: target.id, toId: moveTargetId}})
                .then(() => removeProfile({variables: {id: target.id, deleteTimeSpans: false}}))
                .then(() => afterDelete(target))
                .catch(handleError('Delete Profile', enqueueSnackbar));
        } else {
            removeProfile({variables: {id: target.id, deleteTimeSpans: true}})
                .then(() => afterDelete(target))
                .catch(handleError('Delete Profile', enqueueSnackbar));
        }
    };

    const otherProfiles = deleteTarget ? profiles.filter((p) => p.id !== deleteTarget.id) : [];
    const lastProfile = profiles.length <= 1;

    return (
        <Paper elevation={1} square={true} className={classes.root}>
            <div style={{display: 'flex', gap: 8, marginBottom: 16}}>
                <TextField
                    fullWidth
                    size="small"
                    label="New profile name"
                    value={newName}
                    onChange={(e) => setNewName(e.target.value)}
                    onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                            create();
                        }
                    }}
                    inputProps={{'aria-label': 'New profile name'}}
                />
                <Button variant="outlined" onClick={create}>
                    Create profile
                </Button>
            </div>
            {oidc?.passwordLogin === false ? null : (
                <div style={{marginBottom: 16}}>
                    <Button variant="outlined" onClick={() => setMergeOpen(true)}>
                        Merge another account
                    </Button>
                </div>
            )}
            <Table>
                <TableHead>
                    <TableRow>
                        <TableCell>Name</TableCell>
                        <TableCell style={{width: 120}}>Time entries</TableCell>
                        <TableCell style={{width: 150}} />
                    </TableRow>
                </TableHead>
                <TableBody>
                    {profiles.map((profile) => {
                        const isEditing = editing?.id === profile.id;
                        return (
                            <TableRow key={profile.id}>
                                <TableCell>
                                    {isEditing ? (
                                        <TextField
                                            value={editing.name}
                                            onChange={(e) => setEditing({...editing, name: e.target.value})}
                                            onKeyDown={(e) => {
                                                if (e.key === 'Enter') {
                                                    saveRename();
                                                }
                                            }}
                                            inputProps={{'aria-label': 'Profile name'}}
                                        />
                                    ) : (
                                        profile.name
                                    )}
                                </TableCell>
                                <TableCell>{profile.timeSpanCount}</TableCell>
                                <TableCell align="right">
                                    {isEditing ? (
                                        <>
                                            <IconButton onClick={saveRename} title="Save" size="large">
                                                <DoneIcon />
                                            </IconButton>
                                            <IconButton onClick={() => setEditing(null)} title="Cancel" size="large">
                                                <CloseIcon />
                                            </IconButton>
                                        </>
                                    ) : (
                                        <>
                                            <IconButton
                                                onClick={() => setEditing({id: profile.id, name: profile.name})}
                                                title="Edit"
                                                size="large">
                                                <EditIcon />
                                            </IconButton>
                                            <IconButton
                                                title="Delete"
                                                size="large"
                                                disabled={lastProfile}
                                                onClick={() => prepareDelete(profile)}>
                                                <DeleteIcon />
                                            </IconButton>
                                        </>
                                    )}
                                </TableCell>
                            </TableRow>
                        );
                    })}
                </TableBody>
            </Table>
            {lastProfile ? (
                <Typography variant="caption" color="text.secondary">
                    The last profile cannot be deleted.
                </Typography>
            ) : null}
            <Dialog open={!!deleteTarget} onClose={() => setDeleteTarget(null)} fullWidth>
                <DialogTitle>{`Delete profile '${deleteTarget?.name}'`}</DialogTitle>
                <DialogContent>
                    {deleteTarget && deleteTarget.count > 0 ? (
                        <>
                            <DialogContentText>
                                This profile has {deleteTarget.count} time {deleteTarget.count === 1 ? 'entry' : 'entries'}. Its
                                tags, dashboards and quick-add items are deleted too.
                            </DialogContentText>
                            <RadioGroup value={deleteMode} onChange={(e) => setDeleteMode(e.target.value as 'move' | 'delete')}>
                                <FormControlLabel
                                    value="move"
                                    control={<Radio />}
                                    label={`Move ${deleteTarget.count} entries to another profile`}
                                />
                                {deleteMode === 'move' ? (
                                    <FormControl fullWidth margin="dense">
                                        <InputLabel id="move-profile-label">Target profile</InputLabel>
                                        <Select
                                            labelId="move-profile-label"
                                            label="Target profile"
                                            value={moveTargetId}
                                            onChange={(e) => setMoveTargetId(e.target.value as number)}>
                                            {otherProfiles.map((p) => (
                                                <MenuItem key={p.id} value={p.id}>
                                                    {p.name}
                                                </MenuItem>
                                            ))}
                                        </Select>
                                    </FormControl>
                                ) : null}
                                <FormControlLabel
                                    value="delete"
                                    control={<Radio />}
                                    label={`Delete ${deleteTarget.count} entries`}
                                />
                            </RadioGroup>
                        </>
                    ) : (
                        <DialogContentText>
                            {`Delete profile '${deleteTarget?.name}'? Its tags, dashboards and quick-add items are deleted too.`}
                        </DialogContentText>
                    )}
                </DialogContent>
                <DialogActions>
                    <DialogCancelButton onClick={() => setDeleteTarget(null)}>Cancel</DialogCancelButton>
                    <DialogConfirmButton
                        destructive
                        onClick={confirmDelete}
                        disabled={
                            deleteTarget !== null && deleteTarget.count > 0 && deleteMode === 'move' && moveTargetId === ''
                        }>
                        Delete
                    </DialogConfirmButton>
                </DialogActions>
            </Dialog>
            {mergeOpen ? (
                <MergeAccountDialog
                    open={true}
                    mode="self"
                    close={() => setMergeOpen(false)}
                    onMerged={() => {
                        refetchProfiles().catch(() => undefined);
                    }}
                />
            ) : null}
        </Paper>
    );
};
