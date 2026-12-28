import * as React from 'react';
import Button, {ButtonProps} from '@mui/material/Button';

export const DialogCancelButton: React.FC<ButtonProps> = (props) => <Button variant="outlined" color="primary" {...props} />;

interface DialogConfirmButtonProps extends ButtonProps {
    destructive?: boolean;
}

export const DialogConfirmButton: React.FC<DialogConfirmButtonProps> = ({destructive = false, ...props}) => (
    <Button variant="contained" color={destructive ? 'error' : 'primary'} {...props} />
);
