import * as React from 'react';
import TextField from '@mui/material/TextField';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import {InputLabel} from '@mui/material';
import FormControl from '@mui/material/FormControl';
import FormControlLabel from '@mui/material/FormControlLabel';
import Switch from '@mui/material/Switch';
import {FetchResult, useMutation} from '@apollo/client';
import {AddTagMutation, AddTagMutationVariables} from '../gql/__generated__';
import * as gqlTags from '../gql/tags';
import {TagSelectorEntry} from './tagSelectorEntry';
import {useSnackbar} from 'notistack';
import {handleError} from '../utils/errors';
import {profileHeaders} from '../provider/profileHeader';
import {useProfile} from '../provider/profile';
import {DialogCancelButton, DialogConfirmButton} from '../common/DialogButtons';
import {TagColorField} from './TagColorField';
import {isValidHexColor, normalizeHexColor, randomTagColor} from './color';

interface AddTagDialogProps {
    initialName: string;
    open: boolean;
    close: () => void;
    onAdded?: (tag: TagSelectorEntry['tag']) => void;
    profileId?: number;
}

export const AddTagDialog: React.FC<AddTagDialogProps> = ({close, open, initialName, onAdded = () => {}, profileId}) => {
    const {active} = useProfile();
    const forceGlobal = active === 'all' && profileId === undefined;
    const [name, setName] = React.useState(initialName);
    const [color, setColor] = React.useState(randomTagColor);
    const [description, setDescription] = React.useState('');
    const [global, setGlobal] = React.useState(forceGlobal);
    const {enqueueSnackbar} = useSnackbar();

    const profileContext = profileId === undefined ? undefined : {headers: profileHeaders(profileId)};
    const [addTag] = useMutation<AddTagMutation, AddTagMutationVariables>(gqlTags.AddTag, {
        context: profileContext,
        refetchQueries: [{query: gqlTags.Tags, context: profileContext}],
    });
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!isValidHexColor(color)) {
            return;
        }
        addTag({variables: {name, color: normalizeHexColor(color), description, global: forceGlobal || global}})
            .then((result: FetchResult<AddTagMutation> | void) => {
                close();
                if (result && result.data && result.data.createTag) {
                    onAdded(result.data.createTag);
                }
            })
            .catch(handleError('Add Tag', enqueueSnackbar));
    };

    return (
        <Dialog open={open} onClose={close} aria-labelledby="form-dialog-title" fullWidth>
            <form onSubmit={submit} noValidate autoComplete="off">
                <DialogTitle id="form-dialog-title">Create Tag</DialogTitle>
                <DialogContent>
                    <DialogContentText />
                    <TextField
                        autoFocus
                        margin="dense"
                        id="name"
                        label="Name"
                        type="text"
                        fullWidth
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                    />
                    <TextField
                        margin="dense"
                        id="description"
                        label="Description"
                        type="text"
                        fullWidth
                        multiline
                        maxRows={3}
                        inputProps={{maxLength: 255}}
                        value={description}
                        onChange={(e) => setDescription(e.target.value)}
                    />
                    <FormControl fullWidth margin="dense">
                        <InputLabel htmlFor="color-picker" shrink={true}>
                            Color
                        </InputLabel>
                        <div id="color-picker" style={{marginTop: 25}}>
                            <TagColorField id="color" value={color} onChange={setColor} />
                        </div>
                    </FormControl>
                    <FormControlLabel
                        control={
                            <Switch
                                checked={forceGlobal || global}
                                disabled={forceGlobal}
                                onChange={(e) => setGlobal(e.target.checked)}
                                inputProps={{'aria-label': 'Global (all profiles)'}}
                            />
                        }
                        label="Global (all profiles)"
                    />
                </DialogContent>
                <DialogActions>
                    <DialogCancelButton onClick={close}>Cancel</DialogCancelButton>
                    <DialogConfirmButton type="submit" onClick={submit} disabled={!isValidHexColor(color)}>
                        Create Tag
                    </DialogConfirmButton>
                </DialogActions>
            </form>
        </Dialog>
    );
};
