import * as React from 'react';
import {useMutation, useQuery} from '@apollo/client';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import Paper from '@mui/material/Paper';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import WarningIcon from '@mui/icons-material/Warning';
import makeStyles from '@mui/styles/makeStyles';
import {useSnackbar} from 'notistack';
import * as gqlQuickAdd from '../gql/quickAdd';
import * as gqlTag from '../gql/tags';
import {
    QuickAddTagSetsQuery,
    RemoveQuickAddTagSetMutation,
    RemoveQuickAddTagSetMutationVariables,
    TagsQuery,
} from '../gql/__generated__';
import {CenteredSpinner} from '../common/CenteredSpinner';
import {ConfirmDialog} from '../common/ConfirmDialog';
import {toCustomItems} from '../timespan/customQuickAdd';
import {handleError} from '../utils/errors';
import {QuickAddItemDialog, QuickAddItemDialogItem} from './QuickAddItemDialog';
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

export const QuickAddSettingsPage = () => {
    const classes = useStyles();
    const {active} = useProfile();
    const {enqueueSnackbar} = useSnackbar();
    const quickAddResult = useQuery<QuickAddTagSetsQuery>(gqlQuickAdd.QuickAddTagSets);
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const [addActive, setAddActive] = React.useState(false);
    const [editing, setEditing] = React.useState<QuickAddItemDialogItem | null>(null);
    const [removeConfirm, setRemoveConfirm] = React.useState<QuickAddItemDialogItem | null>(null);
    const [removeItem] = useMutation<RemoveQuickAddTagSetMutation, RemoveQuickAddTagSetMutationVariables>(
        gqlQuickAdd.RemoveQuickAddTagSet,
        {refetchQueries: [{query: gqlQuickAdd.QuickAddTagSets}]}
    );

    if (active === 'all') {
        return <ChooseProfile />;
    }
    if (
        quickAddResult.loading ||
        quickAddResult.error ||
        !quickAddResult.data ||
        !quickAddResult.data.quickAddTagSets ||
        tagsResult.loading ||
        tagsResult.error ||
        !tagsResult.data ||
        !tagsResult.data.tags
    ) {
        return <CenteredSpinner />;
    }

    const knownKeys = new Set(tagsResult.data.tags.map((tag) => tag.key));
    const items = toCustomItems(quickAddResult.data.quickAddTagSets, knownKeys);

    const onClickDelete = () => {
        if (!removeConfirm) {
            return;
        }
        return removeItem({variables: {id: removeConfirm.id}})
            .then(() => enqueueSnackbar('quick-add item deleted', {variant: 'success'}))
            .catch(handleError('Delete Quick-add Item', enqueueSnackbar));
    };

    return (
        <Paper elevation={1} square={true} className={classes.root}>
            <Button
                color={'primary'}
                variant={'outlined'}
                size="small"
                onClick={() => setAddActive(true)}
                fullWidth
                style={{marginBottom: 10}}>
                Create quick-add item
            </Button>
            <Table>
                <TableHead>
                    <TableRow>
                        <TableCell>Name</TableCell>
                        <TableCell>Tags</TableCell>
                        <TableCell style={{width: 150}} />
                    </TableRow>
                </TableHead>
                <TableBody>
                    {items.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={3}>
                                <Typography variant="body2" color="text.secondary">
                                    No custom quick-add items yet.
                                </Typography>
                            </TableCell>
                        </TableRow>
                    ) : null}
                    {items.map((item) => (
                        <TableRow key={item.id}>
                            <TableCell>{item.name}</TableCell>
                            <TableCell>
                                <Typography variant="body2">{item.tagLabel}</Typography>
                                {item.missingKeys.length > 0 ? (
                                    <Typography
                                        color="error"
                                        variant="caption"
                                        style={{display: 'flex', alignItems: 'center', gap: 4, justifyContent: 'center'}}>
                                        <WarningIcon fontSize="inherit" />
                                        Hidden from Daily: unknown tag(s) {item.missingKeys.join(', ')}
                                    </Typography>
                                ) : null}
                            </TableCell>
                            <TableCell align="right">
                                <IconButton
                                    onClick={() => setEditing({id: item.id, name: item.name, tags: item.tags})}
                                    title="Edit"
                                    size="large">
                                    <EditIcon />
                                </IconButton>
                                <IconButton
                                    onClick={() => setRemoveConfirm({id: item.id, name: item.name, tags: item.tags})}
                                    title="Delete"
                                    size="large">
                                    <DeleteIcon />
                                </IconButton>
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            {addActive ? <QuickAddItemDialog open={true} close={() => setAddActive(false)} /> : null}
            {editing ? <QuickAddItemDialog open={true} item={editing} close={() => setEditing(null)} /> : null}
            {removeConfirm ? (
                <ConfirmDialog
                    title={`Delete quick-add item '${removeConfirm.name}'?`}
                    fClose={() => setRemoveConfirm(null)}
                    fOnSubmit={onClickDelete}>
                    <b>This operation cannot be undone.</b>
                </ConfirmDialog>
            ) : null}
        </Paper>
    );
};
