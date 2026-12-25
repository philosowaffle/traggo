import * as React from 'react';
import Popover from '@mui/material/Popover';
import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';
import TextField from '@mui/material/TextField';
import Button from '@mui/material/Button';
import MenuItem from '@mui/material/MenuItem';
import {useQuery} from '@apollo/client';
import {SuggestTagValueQuery, SuggestTagValueQueryVariables} from '../gql/__generated__';
import * as gqlTags from '../gql/tags';
import {TagSelectorEntry, validateTagValue} from './tagSelectorEntry';

export interface TagValueEditorProps {
    anchorEl: HTMLElement | null;
    entry: TagSelectorEntry;
    onSave: (value: string) => Promise<void>;
    onClose: () => void;
}

const errorMessage = (error: unknown): string => {
    if (error && typeof error === 'object' && 'graphQLErrors' in error) {
        const graphQLErrors = (error as {graphQLErrors?: Array<{message: string}>}).graphQLErrors;
        if (graphQLErrors && graphQLErrors.length > 0) {
            return graphQLErrors[0].message;
        }
    }
    if (error instanceof Error && error.message) {
        return error.message;
    }
    return 'failed to save tag value';
};

export const TagValueEditor: React.FC<TagValueEditorProps> = ({anchorEl, entry, onSave, onClose}) => {
    const open = !!anchorEl;
    const [value, setValue] = React.useState(entry.value);
    const [error, setError] = React.useState('');
    const [saving, setSaving] = React.useState(false);
    const inputRef = React.useRef<HTMLInputElement>(null);

    const valueResult = useQuery<SuggestTagValueQuery, SuggestTagValueQueryVariables>(gqlTags.SuggestTagValue, {
        variables: {tag: entry.tag.key, query: value},
        skip: !open,
        fetchPolicy: 'no-cache',
    });
    const suggestions = (valueResult.data && valueResult.data.values) || [];

    React.useEffect(() => {
        if (open && inputRef.current) {
            inputRef.current.focus();
            inputRef.current.select();
        }
    }, [open]);

    const submit = () => {
        if (saving) {
            return;
        }
        const result = validateTagValue(value);
        if ('error' in result) {
            setError(result.error);
            return;
        }
        if (result.value === entry.value) {
            onClose();
            return;
        }
        setError('');
        setSaving(true);
        onSave(result.value)
            .then(() => {
                setSaving(false);
                onClose();
            })
            .catch((e) => {
                setSaving(false);
                setError(errorMessage(e));
            });
    };

    const close = () => {
        if (!saving) {
            onClose();
        }
    };

    return (
        <Popover open={open} anchorEl={anchorEl} onClose={close} anchorOrigin={{vertical: 'bottom', horizontal: 'left'}}>
            <Box
                component="form"
                p={2}
                onSubmit={(e) => {
                    e.preventDefault();
                    submit();
                }}>
                <Box display="flex" alignItems="center" mb={1}>
                    <Typography variant="body2" component="span">
                        {entry.tag.key}:
                    </Typography>
                </Box>
                <TextField
                    label="Value"
                    size="small"
                    fullWidth
                    autoFocus
                    value={value}
                    error={!!error}
                    helperText={error}
                    disabled={saving}
                    inputRef={inputRef}
                    inputProps={{'aria-label': 'Tag value'}}
                    onChange={(e) => {
                        setValue(e.target.value);
                        setError('');
                    }}
                    onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                            e.preventDefault();
                            submit();
                        }
                        if (e.key === 'Escape') {
                            e.preventDefault();
                            e.stopPropagation();
                            close();
                        }
                    }}
                />
                {suggestions.length > 0 && !saving ? (
                    <Box mt={1}>
                        {suggestions.map((suggestion) => (
                            <MenuItem
                                key={suggestion}
                                onClick={() => {
                                    setValue(suggestion);
                                    setError('');
                                    if (inputRef.current) {
                                        inputRef.current.focus();
                                    }
                                }}>
                                {suggestion}
                            </MenuItem>
                        ))}
                    </Box>
                ) : null}
                <Box display="flex" justifyContent="flex-end" mt={1}>
                    <Button type="button" onClick={close} disabled={saving}>
                        Cancel
                    </Button>
                    <Button type="submit" disabled={saving}>
                        Save
                    </Button>
                </Box>
            </Box>
        </Popover>
    );
};
