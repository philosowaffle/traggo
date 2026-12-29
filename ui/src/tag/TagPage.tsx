import * as React from 'react';
import Paper from '@mui/material/Paper';
import makeStyles from '@mui/styles/makeStyles';
import {useMutation, useQuery} from '@apollo/client';
import * as gqlTag from '../gql/tags';
import * as gqlDashboard from '../gql/dashboard';
import * as gqlQuickAdd from '../gql/quickAdd';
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
import {TextField} from '@mui/material';
import Typography from '@mui/material/Typography';
import Button from '@mui/material/Button';
import {
    TagsQuery,
    RemoveTagMutation,
    RemoveTagMutationVariables,
    UpdateTagMutation,
    UpdateTagMutationVariables,
} from '../gql/__generated__';
import {AddTagDialog} from './AddTagDialog';
import {TagColorField} from './TagColorField';
import {isValidHexColor, normalizeHexColor} from './color';
import {TagChip} from '../common/TagChip';
import {handleError} from '../utils/errors';
import {ConfirmDialog} from '../common/ConfirmDialog';
import {useProfile} from '../provider/profile';
import {ChooseProfile} from '../common/ChooseProfile';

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
        maxWidth: 1200,
        margin: '0 auto',
    },
}));

interface EditState {
    key: string;
    newKey: string;
    color: string;
    description: string;
}

const emptyEdit: EditState = {key: '', newKey: '', color: '', description: ''};

export const TagPage = () => {
    const classes = useStyles();
    const {active} = useProfile();
    const {data, loading} = useQuery<TagsQuery>(gqlTag.Tags);
    const [removeTagConfirm, setRemoveTagConfirm] = React.useState('');
    const refetch = {
        refetchQueries: [{query: gqlTag.Tags}, {query: gqlDashboard.Dashboards}, {query: gqlQuickAdd.QuickAddTagSets}],
    };
    const {enqueueSnackbar} = useSnackbar();
    const [removeTag] = useMutation<RemoveTagMutation, RemoveTagMutationVariables>(gqlTag.RemoveTag, refetch);
    const [editing, setEditing] = React.useState<EditState>(emptyEdit);
    const [addActive, setAddActive] = React.useState(false);
    const [updateTag] = useMutation<UpdateTagMutation, UpdateTagMutationVariables>(gqlTag.UpdateTag, refetch);
    if (active === 'all') {
        return <ChooseProfile />;
    }
    if (loading || !data || !data.tags) {
        return <CenteredSpinner />;
    }
    const onClickDelete = () => {
        return removeTag({variables: {key: removeTagConfirm}})
            .then(() => enqueueSnackbar('tag deleted', {variant: 'success'}))
            .catch(handleError('Delete Tag', enqueueSnackbar));
    };

    const tags = data.tags.map((tag) => {
        const onClickSubmit = () => {
            if (!isValidHexColor(editing.color)) {
                return;
            }
            setEditing(emptyEdit);
            updateTag({
                variables: {
                    key: editing.key,
                    newKey: editing.newKey,
                    color: normalizeHexColor(editing.color),
                    description: editing.description,
                },
            })
                .then(() => enqueueSnackbar('tag edited', {variant: 'success'}))
                .catch(handleError('Edit Tag', enqueueSnackbar));
        };
        const isEdited = editing.key === tag.key;
        let descriptionDisplay: React.ReactNode = null;
        if (isEdited) {
            descriptionDisplay = (
                <TextField
                    value={editing.description}
                    onChange={(e) => setEditing({...editing, description: e.target.value})}
                    onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                            onClickSubmit();
                        }
                    }}
                    inputProps={{maxLength: 255}}
                    multiline
                    maxRows={3}
                    style={{minWidth: 128}}
                />
            );
        } else if (tag.description) {
            descriptionDisplay = (
                <Typography variant="body2" color="text.secondary">
                    {tag.description}
                </Typography>
            );
        }
        return (
            <TableRow key={tag.key}>
                <TableCell>
                    {isEdited ? (
                        <TextField
                            value={editing.newKey}
                            onChange={(e) => setEditing({...editing, newKey: e.target.value})}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter') {
                                    onClickSubmit();
                                }
                            }}
                            onSubmit={onClickSubmit}
                            style={{minWidth: 128}}
                        />
                    ) : (
                        tag.key
                    )}
                </TableCell>
                <TableCell style={{minWidth: 128}}>{descriptionDisplay}</TableCell>
                <TableCell style={{minWidth: 128}}>
                    {isEdited ? (
                        <TagColorField
                            value={editing.color}
                            onChange={(c) => setEditing({...editing, color: c})}
                            onEnter={onClickSubmit}
                        />
                    ) : (
                        <TagChip label={tag.color} color={tag.color} />
                    )}
                </TableCell>
                <TableCell align="right">{tag.usages}</TableCell>
                <TableCell align="right">
                    {isEdited ? (
                        <>
                            <IconButton
                                onClick={onClickSubmit}
                                title="Save"
                                size="large"
                                disabled={!isValidHexColor(editing.color)}>
                                <DoneIcon />
                            </IconButton>
                            <IconButton onClick={() => setEditing(emptyEdit)} title="Cancel" size="large">
                                <CloseIcon />
                            </IconButton>
                        </>
                    ) : (
                        <>
                            <IconButton
                                onClick={() =>
                                    setEditing({
                                        key: tag.key,
                                        newKey: tag.key,
                                        color: tag.color,
                                        description: tag.description,
                                    })
                                }
                                title="Edit"
                                size="large">
                                <EditIcon />
                            </IconButton>
                            <IconButton onClick={() => setRemoveTagConfirm(tag.key)} title="Delete" size="large">
                                <DeleteIcon />
                            </IconButton>
                        </>
                    )}
                </TableCell>
            </TableRow>
        );
    });

    return (
        <Paper elevation={1} square={true} className={classes.root}>
            <Button
                color={'primary'}
                variant={'outlined'}
                size="small"
                onClick={() => setAddActive(true)}
                fullWidth
                style={{marginBottom: 10}}>
                Create Tag
            </Button>
            <Table>
                <TableHead>
                    <TableRow>
                        <TableCell>Key</TableCell>
                        <TableCell>Description</TableCell>
                        <TableCell>Color</TableCell>
                        <TableCell style={{width: 100}}>Usages</TableCell>
                        <TableCell style={{width: 150}} />
                    </TableRow>
                </TableHead>
                <TableBody>
                    {addActive ? <AddTagDialog initialName={''} open={true} close={() => setAddActive(false)} /> : null}
                    {tags}
                    {removeTagConfirm ? (
                        <ConfirmDialog
                            title={`Delete Tag ${removeTagConfirm}`}
                            fClose={() => setRemoveTagConfirm('')}
                            fOnSubmit={onClickDelete}>
                            <b>This operation cannot be undone.</b> Deleting the tag will remove all references in time spans.
                        </ConfirmDialog>
                    ) : null}
                </TableBody>
            </Table>
        </Paper>
    );
};
