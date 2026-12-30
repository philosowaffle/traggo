import * as React from 'react';
import {useMutation} from '@apollo/client';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import FormControl from '@mui/material/FormControl';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import {useSnackbar} from 'notistack';
import {CopyTagsToProfileMutation, CopyTagsToProfileMutationVariables} from '../gql/__generated__';
import * as gqlTags from '../gql/tags';
import {DialogCancelButton, DialogConfirmButton} from '../common/DialogButtons';
import {ProfileInfo} from '../provider/profile';
import {handleError} from '../utils/errors';

interface CopyTagsDialogProps {
    selectedKeys: string[];
    activeProfileId: number;
    profiles: ProfileInfo[];
    close: () => void;
    onSuccess: (copied: string[], skipped: string[], targetName: string) => void;
}

export const CopyTagsDialog: React.FC<CopyTagsDialogProps> = ({selectedKeys, activeProfileId, profiles, close, onSuccess}) => {
    const targets = profiles.filter((p) => p.id !== activeProfileId);
    const [targetId, setTargetId] = React.useState<number | ''>(targets.length > 0 ? targets[0].id : '');
    const [copyTags, {loading}] = useMutation<CopyTagsToProfileMutation, CopyTagsToProfileMutationVariables>(
        gqlTags.CopyTagsToProfile
    );
    const {enqueueSnackbar} = useSnackbar();

    const submit = () => {
        if (targetId === '') {
            return;
        }
        const target = targets.find((p) => p.id === targetId);
        copyTags({variables: {toProfileId: targetId, keys: selectedKeys}})
            .then((response) => {
                const result = response.data?.copyTagsToProfile;
                if (result && target) {
                    onSuccess(result.copied, result.skipped, target.name);
                }
            })
            .catch(handleError('Copy Tags', enqueueSnackbar));
    };

    return (
        <Dialog open={true} onClose={close} aria-labelledby="copy-tags-title" fullWidth>
            <DialogTitle id="copy-tags-title">Copy Tags to Profile</DialogTitle>
            <DialogContent>
                <DialogContentText>
                    Copying creates tag definitions in the target profile. Tags that already exist there are skipped and left
                    unchanged.
                </DialogContentText>
                <div style={{marginBottom: 8}}>{selectedKeys.join(', ')}</div>
                <FormControl fullWidth margin="dense">
                    <InputLabel id="copy-tags-target-label">Target profile</InputLabel>
                    <Select
                        labelId="copy-tags-target-label"
                        id="copy-tags-target"
                        value={targetId}
                        label="Target profile"
                        onChange={(e) => setTargetId(e.target.value as number)}>
                        {targets.map((p) => (
                            <MenuItem key={p.id} value={p.id}>
                                {p.name}
                            </MenuItem>
                        ))}
                    </Select>
                </FormControl>
            </DialogContent>
            <DialogActions>
                <DialogCancelButton onClick={close}>Cancel</DialogCancelButton>
                <DialogConfirmButton onClick={submit} disabled={targetId === '' || loading || selectedKeys.length === 0}>
                    Copy
                </DialogConfirmButton>
            </DialogActions>
        </Dialog>
    );
};
