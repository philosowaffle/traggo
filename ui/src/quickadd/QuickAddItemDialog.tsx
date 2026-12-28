import * as React from 'react';
import {useMutation, useQuery} from '@apollo/client';
import Alert from '@mui/material/Alert';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import {useSnackbar} from 'notistack';
import * as gqlQuickAdd from '../gql/quickAdd';
import * as gqlTag from '../gql/tags';
import {
    CreateQuickAddTagSetMutation,
    CreateQuickAddTagSetMutationVariables,
    TagsQuery,
    UpdateQuickAddTagSetMutation,
    UpdateQuickAddTagSetMutationVariables,
} from '../gql/__generated__';
import {FormTagSelector} from '../tag/FormTagSelector';
import {InputTag, TagSelectorEntry, toInputTags, toTagSelectorEntry} from '../tag/tagSelectorEntry';
import {handleError} from '../utils/errors';
import {DialogCancelButton, DialogConfirmButton} from '../common/DialogButtons';

export interface QuickAddItemDialogItem {
    id: number;
    name: string;
    tags: InputTag[];
}

interface QuickAddItemDialogProps {
    open: boolean;
    close: () => void;
    item?: QuickAddItemDialogItem;
}

export const QuickAddItemDialog: React.FC<QuickAddItemDialogProps> = ({open, close, item}) => {
    const {enqueueSnackbar} = useSnackbar();
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const [name, setName] = React.useState(item ? item.name : '');
    const [selectedEntries, setSelectedEntries] = React.useState<TagSelectorEntry[]>([]);
    const [initialized, setInitialized] = React.useState(false);

    const refetch = {refetchQueries: [{query: gqlQuickAdd.QuickAddTagSets}]};
    const [createItem] = useMutation<CreateQuickAddTagSetMutation, CreateQuickAddTagSetMutationVariables>(
        gqlQuickAdd.CreateQuickAddTagSet,
        refetch
    );
    const [updateItem] = useMutation<UpdateQuickAddTagSetMutation, UpdateQuickAddTagSetMutationVariables>(
        gqlQuickAdd.UpdateQuickAddTagSet,
        refetch
    );

    const tags = tagsResult.data && tagsResult.data.tags ? tagsResult.data.tags : [];
    const knownKeys = new Set(tags.map((tag) => tag.key));
    const missingTags = item ? item.tags.filter((tag) => !knownKeys.has(tag.key)) : [];

    React.useEffect(() => {
        if (initialized || tagsResult.loading || !tagsResult.data || !tagsResult.data.tags) {
            return;
        }
        if (item) {
            const validTags = item.tags.filter((tag) => knownKeys.has(tag.key));
            setSelectedEntries(toTagSelectorEntry(tagsResult.data.tags, validTags));
        }
        setInitialized(true);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [initialized, tagsResult.loading, tagsResult.data, item]);

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        const trimmedName = name.trim();
        const inputTags = toInputTags(selectedEntries);
        if (!trimmedName || inputTags.length === 0) {
            return;
        }
        const request = item
            ? updateItem({variables: {id: item.id, name: trimmedName, tags: inputTags}})
            : createItem({variables: {name: trimmedName, tags: inputTags}});
        request
            .then(() => {
                enqueueSnackbar(item ? 'quick-add item edited' : 'quick-add item created', {variant: 'success'});
                close();
            })
            .catch(handleError('Save Quick-add Item', enqueueSnackbar));
    };

    if (tagsResult.error || tagsResult.loading || !tagsResult.data || !tagsResult.data.tags) {
        return null;
    }

    const canSave = name.trim().length > 0 && selectedEntries.length > 0;

    return (
        <Dialog open={open} onClose={close} aria-labelledby="quick-add-dialog-title" fullWidth>
            <form onSubmit={submit} noValidate autoComplete="off">
                <DialogTitle id="quick-add-dialog-title">{item ? 'Edit quick-add item' : 'Create quick-add item'}</DialogTitle>
                <DialogContent>
                    <TextField
                        autoFocus
                        margin="dense"
                        id="name"
                        label="Name"
                        type="text"
                        fullWidth
                        required
                        inputProps={{maxLength: 50}}
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                    />
                    {missingTags.length > 0 ? (
                        <Alert severity="warning" style={{marginTop: 10}}>
                            Removed tags no longer exist and will be dropped on save:{' '}
                            {missingTags.map((tag) => `${tag.key}:${tag.value}`).join(', ')}
                        </Alert>
                    ) : null}
                    <FormTagSelector
                        label="Tags"
                        required
                        createTags={false}
                        allowDuplicateKeys={false}
                        selectedEntries={selectedEntries}
                        onSelectedEntriesChanged={setSelectedEntries}
                    />
                </DialogContent>
                <DialogActions>
                    <DialogCancelButton onClick={close}>Cancel</DialogCancelButton>
                    <DialogConfirmButton type="submit" disabled={!canSave}>
                        {item ? 'Save' : 'Create'}
                    </DialogConfirmButton>
                </DialogActions>
            </form>
        </Dialog>
    );
};
