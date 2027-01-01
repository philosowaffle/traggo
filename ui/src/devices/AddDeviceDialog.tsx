import * as React from 'react';
import TextField from '@mui/material/TextField';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import * as gqlDevice from '../gql/device';
import {FetchResult, useMutation} from '@apollo/client';
import {CreateDeviceMutation, CreateDeviceMutationVariables, DeviceType} from '../gql/__generated__';
import {useSnackbar} from 'notistack';
import {handleError} from '../utils/errors';
import Select from '@mui/material/NativeSelect';
import FormControl from '@mui/material/FormControl';
import InputLabel from '@mui/material/InputLabel';
import Button from '@mui/material/Button';
import {DialogCancelButton, DialogConfirmButton} from '../common/DialogButtons';

interface AddTagDialogProps {
    initialName: string;
    open: boolean;
    close: () => void;
}

type ExpiryOption = '30' | '90' | '365' | 'never';

const expiryOptions: Array<{value: ExpiryOption; label: string}> = [
    {value: '30', label: '30 days'},
    {value: '90', label: '90 days'},
    {value: '365', label: '365 days'},
    {value: 'never', label: 'Never'},
];

export const AddDeviceDialog: React.FC<AddTagDialogProps> = ({close, open, initialName}) => {
    const [token, setToken] = React.useState('');
    const [name, setName] = React.useState(initialName);
    const [expiry, setExpiry] = React.useState<ExpiryOption>('90');
    const {enqueueSnackbar} = useSnackbar();

    const [addDevice] = useMutation<CreateDeviceMutation, CreateDeviceMutationVariables>(gqlDevice.CreateDevice, {
        refetchQueries: [{query: gqlDevice.Devices}],
    });
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        const variables: CreateDeviceMutationVariables = {deviceType: DeviceType.NoExpiry, name};
        if (expiry !== 'never') {
            variables.expiresInDays = Number(expiry);
        }
        addDevice({variables})
            .then((result: FetchResult<CreateDeviceMutation>) => {
                if (result.data && result.data.device) {
                    enqueueSnackbar('API token created', {variant: 'success'});
                    setToken(result.data.device.token);
                }
            })
            .catch(handleError('Create Dialog', enqueueSnackbar));
    };

    const copyToken = () => {
        if (navigator.clipboard) {
            navigator.clipboard
                .writeText(token)
                .then(() => enqueueSnackbar('token copied', {variant: 'success'}))
                .catch(() => enqueueSnackbar('could not copy token', {variant: 'warning'}));
        }
    };

    return (
        <Dialog
            open={open}
            onClose={() => {
                if (token === '') {
                    close();
                }
            }}
            aria-labelledby="form-dialog-title"
            fullWidth>
            {token === '' ? (
                <form onSubmit={submit} noValidate autoComplete="off">
                    <DialogTitle id="form-dialog-title">Create API token / device</DialogTitle>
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
                        <FormControl margin={'normal'} fullWidth>
                            <InputLabel>Expires</InputLabel>
                            <Select
                                value={expiry}
                                onChange={(e) => setExpiry(e.target.value as ExpiryOption)}
                                fullWidth
                                inputProps={{'aria-label': 'Expires'}}>
                                {expiryOptions.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                            </Select>
                        </FormControl>
                    </DialogContent>
                    <DialogActions>
                        <DialogCancelButton onClick={close}>Cancel</DialogCancelButton>
                        <DialogConfirmButton type="submit" onClick={submit}>
                            Create API token
                        </DialogConfirmButton>
                    </DialogActions>
                </form>
            ) : (
                <>
                    <DialogTitle id="form-dialog-title">API token created</DialogTitle>
                    <DialogContent>
                        <DialogContentText>
                            Copy this token and save it somewhere because you cannot obtain it after closing this dialog.
                            <br /> <b>{token}</b>
                            <br />
                            <br />
                            Use it with <code>Authorization: Bearer &lt;token&gt;</code>.
                        </DialogContentText>
                        <Button variant="outlined" size="small" onClick={copyToken}>
                            Copy
                        </Button>
                    </DialogContent>
                    <DialogActions>
                        <DialogConfirmButton onClick={close}>Close</DialogConfirmButton>
                    </DialogActions>
                </>
            )}
        </Dialog>
    );
};
