import * as React from 'react';
import TextField from '@mui/material/TextField';
import {HexColorPicker} from 'react-colorful';
import {isValidHexColor, normalizeHexColor} from './color';

interface TagColorFieldProps {
    value: string;
    onChange: (value: string) => void;
    id?: string;
    onEnter?: () => void;
}

export const TagColorField: React.FC<TagColorFieldProps> = ({value, onChange, id, onEnter}) => {
    const valid = isValidHexColor(value);
    const lastValid = React.useRef<string>('#000000');
    if (valid) {
        lastValid.current = normalizeHexColor(value);
    }

    return (
        <div>
            <HexColorPicker color={valid ? normalizeHexColor(value) : lastValid.current} onChange={onChange} />
            <TextField
                id={id}
                size="small"
                margin="dense"
                label="Hex"
                value={value}
                onChange={(e) => onChange(e.target.value)}
                onKeyDown={(e) => {
                    if (onEnter && e.key === 'Enter') {
                        e.preventDefault();
                        onEnter();
                    }
                }}
                error={!valid}
                helperText={valid ? ' ' : 'Use a hex color like #1a2b3c'}
                inputProps={{maxLength: 7, spellCheck: false, 'aria-label': 'Hex color'}}
            />
        </div>
    );
};
