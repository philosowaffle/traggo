import React from 'react';
import FormControl from '@mui/material/FormControl';
import InputLabel from '@mui/material/InputLabel';
import {TagSelector, TagSelectorProps} from './TagSelector';

interface FormTagSelectorProps extends TagSelectorProps {
    label: string;
    required?: boolean;
}

export const FormTagSelector = ({label, required = false, ...props}: FormTagSelectorProps) => {
    const id = React.useId();
    return (
        <FormControl variant="outlined" margin="dense" fullWidth required={required}>
            <InputLabel htmlFor={id} shrink={props.selectedEntries.length > 0 ? true : undefined}>
                {label}
            </InputLabel>
            <TagSelector {...props} variant="outlined" label={label} inputId={id} />
        </FormControl>
    );
};
