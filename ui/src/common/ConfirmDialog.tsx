import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import React from 'react';
import {DialogCancelButton, DialogConfirmButton} from './DialogButtons';

interface Props {
    title: string;
    fClose: () => void;
    fOnSubmit: () => void;
    destructive?: boolean;
}

export const ConfirmDialog: React.FC<React.PropsWithChildren<Props>> = ({
    children,
    title,
    fClose,
    fOnSubmit,
    destructive = true,
}) => {
    const submitAndClose = () => {
        fOnSubmit();
        fClose();
    };
    return (
        <Dialog open={true} onClose={fClose} aria-labelledby="form-dialog-title" className="confirm-dialog">
            <DialogTitle id="form-dialog-title">{title}</DialogTitle>
            <DialogContent>
                <DialogContentText>{children}</DialogContentText>
            </DialogContent>
            <DialogActions>
                <DialogCancelButton onClick={fClose} className="cancel">
                    No
                </DialogCancelButton>
                <DialogConfirmButton destructive={destructive} onClick={submitAndClose} autoFocus className="confirm">
                    Yes
                </DialogConfirmButton>
            </DialogActions>
        </Dialog>
    );
};
