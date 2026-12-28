import * as React from 'react';
import {TagsQuery} from '../gql/__generated__';
import * as gqlTags from '../gql/tags';
import {useQuery} from '@apollo/client';
import {useError} from '../utils/errors';
import Typography from '@mui/material/Typography';
import Tooltip from '@mui/material/Tooltip';
import MenuItem from '@mui/material/MenuItem';
import {AddTagDialog} from './AddTagDialog';
import {TagSelectorEntry, itemLabel, label, addValues, replaceEntryValue, removeEntry} from './tagSelectorEntry';
import {useSuggest} from './suggest';
import {profileHeaders} from '../provider/profileHeader';
import {TagValueEditor} from './TagValueEditor';
import Paper from '@mui/material/Paper';
import Popper from '@mui/material/Popper';
import ClickAwayListener from '@mui/material/ClickAwayListener';
import Input from '@mui/material/Input';
import OutlinedInput from '@mui/material/OutlinedInput';
import {useStateAndDelegateWithDelayOnChange} from '../utils/hooks';
import {TagChip} from '../common/TagChip';
import {zIndexLayers} from '../common/zIndex';
import {Theme} from '@mui/material/styles';

import makeStyles from '@mui/styles/makeStyles';

const useStyles = makeStyles((theme: Theme) => ({
    root: {
        width: '100%',
    },
    inputRoot: {display: 'flex', flexWrap: 'wrap', cursor: 'text', width: '100%'},
    inputInput: {height: 40, minWidth: 150, flexGrow: 1},
    outlinedRoot: {
        flexWrap: 'wrap',
        cursor: 'text',
        padding: theme.spacing(1.125),
    },
    outlinedInput: {
        minWidth: 150,
        flexGrow: 1,
        width: 0,
        padding: '7.5px 4px 7.5px 5px',
    },
    outlinedPlaceholderHidden: {
        '& input::placeholder': {
            opacity: 0,
        },
    },
}));

const tagsQueryOptions = (profileId?: number) =>
    profileId === undefined
        ? {fetchPolicy: 'cache-first' as const}
        : {context: {headers: profileHeaders(profileId)}, fetchPolicy: 'no-cache' as const};

export interface TagSelectorProps {
    onSelectedEntriesChanged: (entries: TagSelectorEntry[]) => void;
    selectedEntries: TagSelectorEntry[];
    dialogOpen?: React.Dispatch<React.SetStateAction<boolean>>;
    onCtrlEnter?: () => void;
    createTags?: boolean;
    allowDuplicateKeys?: boolean;
    onlySelectKeys?: boolean;
    editInPlace?: boolean;
    onEntryValueEdited?: (entries: TagSelectorEntry[]) => Promise<void>;
    onEntryDeleted?: (entries: TagSelectorEntry[]) => Promise<void>;
    profileId?: number;
    variant?: 'inline' | 'outlined';
    label?: React.ReactNode;
    inputId?: string;
}

export const TagSelector: React.FC<TagSelectorProps> = ({
    selectedEntries,
    onSelectedEntriesChanged: setSelectedEntries,
    dialogOpen = () => {},
    onCtrlEnter,
    createTags = true,
    allowDuplicateKeys = false,
    onlySelectKeys = false,
    editInPlace = false,
    onEntryValueEdited,
    onEntryDeleted,
    profileId,
    variant = 'inline',
    label: fieldLabel,
    inputId,
}) => {
    const classes = useStyles();
    const [tooltipErrorActive, tooltipError, showTooltipError] = useError(4000);
    const [open, setOpen] = React.useState(false);
    const [focused, setFocused] = React.useState(false);
    const [currentValue, setCurrentValueInternal] = React.useState('');
    const [highlightedIndex, setHighlightedIndex] = React.useState<number>(0);
    const [addDialogOpen, setAddDialogOpen] = useStateAndDelegateWithDelayOnChange<boolean>(false, dialogOpen);
    const [, setValueEditorOpen] = useStateAndDelegateWithDelayOnChange<boolean>(false, dialogOpen);
    const [editing, setEditing] = React.useState<{index: number; anchor: HTMLElement} | null>(null);
    const editInPlaceEnabled = editInPlace && onEntryValueEdited !== undefined && !onlySelectKeys;
    const input = React.useRef<null | HTMLInputElement>(null);
    const container = React.useRef<null | HTMLElement>(null);

    const tagsResult = useQuery<TagsQuery>(gqlTags.Tags, tagsQueryOptions(profileId));

    const suggestions = useSuggest(
        tagsResult,
        currentValue,
        selectedEntries,
        onlySelectKeys,
        allowDuplicateKeys,
        createTags,
        profileId
    );

    if (tagsResult.error || tagsResult.loading || !tagsResult.data || !tagsResult.data.tags) {
        return null;
    }

    const setCurrentValue = (newValue: string) => {
        if (currentValue.indexOf(' ') !== -1) {
            throw new Error('old value should never contain a space');
        }
        setHighlightedIndex(0);

        if (newValue.indexOf(' ') !== -1) {
            const {errors, entries} = addValues(newValue, tagsResult, selectedEntries, onlySelectKeys, allowDuplicateKeys);

            setSelectedEntries([...selectedEntries, ...entries]);

            if (errors.length > 0) {
                if (errors.length === 1) {
                    showTooltipError(errors[0].error);
                } else {
                    showTooltipError('skipped tags because:\n' + errors.map((e) => e.error).join('\n'));
                }
                setCurrentValueInternal(errors[errors.length - 1].value);
                setOpen(true);
            } else {
                setCurrentValueInternal('');
                setOpen(false);
            }
            return;
        }

        setCurrentValueInternal(newValue);
        setOpen(true);
    };

    const focusInput = () => {
        if (input.current) {
            input.current.focus();
        }
    };

    const trySubmit = (entry: TagSelectorEntry) => {
        if (entry.tag.alreadyUsed) {
            return;
        }
        if (entry.tag.create) {
            setAddDialogOpen(true);
            return;
        }

        focusInput();

        if (!onlySelectKeys && !entry.value) {
            const newValue = entry.tag.key + ':';
            if (currentValue !== newValue) {
                setHighlightedIndex(0);
                setCurrentValue(newValue);
            } else {
                showTooltipError('enter a value after the colon');
            }
            return;
        }

        setSelectedEntries([...selectedEntries, entry]);
        setCurrentValue('');
        setOpen(false);
    };

    const onTagClicked = (entry: TagSelectorEntry, edit: boolean) => {
        // Prevent overwriting text that's already being edited
        if (currentValue && edit) {
            showTooltipError('Input is not empty. Use ctrl+click to delete tag without editing.');
            return;
        }

        setSelectedEntries(selectedEntries.filter((selected) => selected !== entry));

        if (edit) {
            setCurrentValueInternal(itemLabel(entry, onlySelectKeys));
            setOpen(true);
        }

        focusInput();
    };

    const openValueEditor = (index: number, anchor: HTMLElement) => {
        setEditing({index, anchor});
        setValueEditorOpen(true);
    };

    const closeValueEditor = () => {
        setEditing(null);
        setValueEditorOpen(false);
    };

    const saveEntryValue = async (value: string) => {
        if (!editing || !onEntryValueEdited) {
            return;
        }
        await onEntryValueEdited(replaceEntryValue(selectedEntries, editing.index, value));
    };

    const deleteEntry = async () => {
        if (!editing || !onEntryDeleted) {
            return;
        }
        await onEntryDeleted(removeEntry(selectedEntries, editing.index));
        closeValueEditor();
    };

    const onKeyDown = (event: React.KeyboardEvent) => {
        if (!currentValue && selectedEntries.length && event.key === 'Backspace') {
            event.preventDefault();
            const last = selectedEntries[selectedEntries.length - 1];
            setSelectedEntries(selectedEntries.slice(0, selectedEntries.length - 1));
            setCurrentValue(event.ctrlKey ? '' : itemLabel(last, onlySelectKeys));
        }
        if (event.key === 'ArrowUp') {
            event.preventDefault();
            setHighlightedIndex(highlightedIndex === 0 ? suggestions.length - 1 : highlightedIndex - 1);
        }
        if (event.key === 'ArrowDown') {
            event.preventDefault();
            setHighlightedIndex(highlightedIndex === suggestions.length - 1 ? 0 : highlightedIndex + 1);
        }
        if (event.key === 'Enter' && highlightedIndex < suggestions.length) {
            event.preventDefault();
            if (!currentValue && event.ctrlKey && onCtrlEnter) {
                onCtrlEnter();
            } else {
                trySubmit(suggestions[highlightedIndex]);
            }
        }
        if (event.key === 'Escape' && input.current) {
            event.preventDefault();
            setOpen(false);
        }
        if (event.key === 'Tab') {
            setOpen(false);
        }
    };

    const chips = toChips(
        selectedEntries,
        onlySelectKeys,
        onTagClicked,
        editInPlaceEnabled ? openValueEditor : undefined,
        editInPlaceEnabled
    );

    return (
        <ClickAwayListener onClickAway={() => setOpen(false)}>
            <div className={classes.root}>
                <Tooltip
                    disableFocusListener
                    disableHoverListener
                    disableTouchListener
                    open={tooltipErrorActive}
                    PopperProps={{style: {zIndex: zIndexLayers.tagErrorTooltip}}}
                    placement={'top'}
                    title={
                        <Typography color="inherit" style={{whiteSpace: 'pre-line'}}>
                            {tooltipError}
                        </Typography>
                    }>
                    <TagField
                        variant={variant}
                        hasChips={selectedEntries.length > 0}
                        chips={chips}
                        containerRef={container}
                        inputRef={input}
                        value={currentValue}
                        focused={focused}
                        onFocus={() => {
                            setFocused(true);
                            setOpen(true);
                        }}
                        onBlur={() => setFocused(false)}
                        onKeyDown={onKeyDown}
                        onChange={setCurrentValue}
                        onClick={focusInput}
                        inputId={inputId}
                        label={fieldLabel}
                    />
                </Tooltip>

                <SuggestionList
                    open={open && !addDialogOpen && !editing}
                    anchorEl={container.current}
                    suggestions={suggestions}
                    highlightedIndex={highlightedIndex}
                    onlySelectKeys={onlySelectKeys}
                    onSelect={trySubmit}
                />
                {editing && editInPlaceEnabled && selectedEntries[editing.index] ? (
                    <TagValueEditor
                        key={editing.index}
                        anchorEl={editing.anchor}
                        entry={selectedEntries[editing.index]}
                        profileId={profileId}
                        onSave={saveEntryValue}
                        onDelete={optionalDelete(onEntryDeleted, deleteEntry)}
                        onClose={closeValueEditor}
                    />
                ) : null}
                {addDialogOpen && (
                    <AddTagDialog
                        profileId={profileId}
                        onAdded={(tag) => {
                            tagsResult.refetch().catch(() => undefined);
                            const valuePart = currentValue.split(':')[1] || '';
                            trySubmit({tag, value: valuePart});
                        }}
                        open={true}
                        initialName={currentValue.split(':')[0]}
                        close={() => {
                            setTimeout(focusInput, 50);
                            setAddDialogOpen(false);
                        }}
                    />
                )}
            </div>
        </ClickAwayListener>
    );
};

interface TagFieldProps extends Omit<
    React.HTMLAttributes<HTMLElement>,
    'onChange' | 'onClick' | 'onFocus' | 'onKeyDown' | 'onBlur'
> {
    variant: 'inline' | 'outlined';
    hasChips: boolean;
    chips: React.ReactNode;
    containerRef: React.MutableRefObject<HTMLElement | null>;
    inputRef: React.MutableRefObject<HTMLInputElement | null>;
    value: string;
    focused: boolean;
    onFocus: () => void;
    onBlur: () => void;
    onKeyDown: (event: React.KeyboardEvent) => void;
    onChange: (value: string) => void;
    onClick: () => void;
    inputId?: string;
    label?: React.ReactNode;
}

const TagField = React.forwardRef<HTMLElement, TagFieldProps>(function TagFieldImpl(
    {
        variant,
        hasChips,
        chips,
        containerRef,
        inputRef,
        value,
        focused,
        onFocus,
        onBlur,
        onKeyDown,
        onChange,
        onClick,
        inputId,
        label: inputLabel,
        ...rest
    },
    forwardedRef
) {
    const classes = useStyles();
    const setFieldRef = (node: HTMLElement | null) => {
        containerRef.current = node;
        if (typeof forwardedRef === 'function') {
            forwardedRef(node);
        } else if (forwardedRef) {
            forwardedRef.current = node;
        }
    };
    const className = [rest.className, variant === 'outlined' ? classes.outlinedRoot : classes.inputRoot]
        .filter(Boolean)
        .join(' ');
    if (variant === 'outlined') {
        const showPlaceholder = focused || hasChips || value.length > 0;
        return (
            <OutlinedInput
                {...(rest as Partial<React.ComponentProps<typeof OutlinedInput>>)}
                ref={(ref) => setFieldRef(ref as HTMLElement | null)}
                id={inputId}
                label={inputLabel}
                fullWidth
                notched={hasChips ? true : undefined}
                startAdornment={hasChips ? chips : undefined}
                value={value}
                inputRef={(ref) => (inputRef.current = ref)}
                onFocus={onFocus}
                onBlur={onBlur}
                onKeyDown={onKeyDown}
                onChange={(e) => onChange(e.target.value)}
                placeholder="Enter Tags"
                onClick={onClick}
                className={[className, !showPlaceholder && classes.outlinedPlaceholderHidden].filter(Boolean).join(' ')}
                classes={{input: classes.outlinedInput}}
            />
        );
    }
    return (
        <div {...rest} ref={setFieldRef} className={className} onClick={onClick}>
            {chips}
            <Input
                margin="none"
                value={value}
                inputRef={(ref) => (inputRef.current = ref)}
                onFocus={onFocus}
                onBlur={onBlur}
                onKeyDown={onKeyDown}
                disableUnderline={true}
                onChange={(e) => onChange(e.target.value)}
                placeholder="Enter Tags"
                className={classes.inputInput}
            />
        </div>
    );
});

interface SuggestionListProps {
    open: boolean;
    anchorEl: HTMLElement | null;
    suggestions: TagSelectorEntry[];
    highlightedIndex: number;
    onlySelectKeys: boolean;
    onSelect: (entry: TagSelectorEntry) => void;
}

const SuggestionList: React.FC<SuggestionListProps> = ({
    open,
    anchorEl,
    suggestions,
    highlightedIndex,
    onlySelectKeys,
    onSelect,
}) => {
    if (!anchorEl) {
        return null;
    }
    return (
        <Popper
            open={open}
            anchorEl={anchorEl}
            placement="bottom-start"
            style={{zIndex: zIndexLayers.tagSuggestions, width: anchorEl.clientWidth || 300}}
            modifiers={[
                {name: 'flip', enabled: true},
                {name: 'preventOverflow', options: {padding: 8}},
            ]}>
            <Paper
                square
                data-testid="tag-suggestions"
                onMouseDown={(e) => e.preventDefault()}
                sx={{mt: 1, maxHeight: 'min(320px, 40vh)', overflowY: 'auto'}}>
                {suggestions.map((entry, index) => (
                    <Item
                        key={label(entry)}
                        entry={entry}
                        onClick={onSelect}
                        selected={index === highlightedIndex}
                        onlySelectKeys={onlySelectKeys}
                    />
                ))}
            </Paper>
        </Popper>
    );
};

interface ItemProps {
    entry: TagSelectorEntry;
    selected: boolean;
    onlySelectKeys: boolean;
    onClick: (entry: TagSelectorEntry) => void;
}

const Item: React.FC<ItemProps> = ({entry, selected, onlySelectKeys, onClick}) => {
    return (
        <MenuItem
            key={entry.tag.key}
            selected={selected}
            component="a"
            onClick={() => onClick(entry)}
            disabled={entry.tag.alreadyUsed}
            style={{
                fontWeight: selected ? 500 : 400,
                flexDirection: 'column',
                alignItems: 'stretch',
                justifyContent: 'center',
            }}>
            {itemLabel(entry, onlySelectKeys)}
            {entry.tag.description ? (
                <Typography variant="caption" color="text.secondary" display="block" noWrap title={entry.tag.description}>
                    {entry.tag.description}
                </Typography>
            ) : null}
        </MenuItem>
    );
};

const optionalDelete = (
    onEntryDeleted: ((entries: TagSelectorEntry[]) => Promise<void>) | undefined,
    deleteEntry: () => Promise<void>
): (() => Promise<void>) | undefined => (onEntryDeleted ? deleteEntry : undefined);

const toChips = (
    entries: TagSelectorEntry[],
    onlySelectKeys: boolean,
    onClick: (entry: TagSelectorEntry, edit: boolean) => void,
    onEdit: ((index: number, anchor: HTMLElement) => void) | undefined,
    focusable: boolean
) => {
    return entries.map((entry, index) => (
        <TagChip
            key={`${index}-${itemLabel(entry, onlySelectKeys)}`}
            label={itemLabel(entry, onlySelectKeys)}
            color={entry.tag.color}
            focusable={focusable}
            onClick={(e) => {
                if (onEdit && !e.ctrlKey) {
                    e.stopPropagation();
                    onEdit(index, e.currentTarget);
                } else {
                    onClick(entry, !e.ctrlKey);
                }
            }}
        />
    ));
};
