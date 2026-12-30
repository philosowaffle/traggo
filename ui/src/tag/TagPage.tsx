import * as React from 'react';
import Paper from '@mui/material/Paper';
import makeStyles from '@mui/styles/makeStyles';
import {useMutation, useQuery} from '@apollo/client';
import * as gqlTag from '../gql/tags';
import * as gqlDashboard from '../gql/dashboard';
import * as gqlQuickAdd from '../gql/quickAdd';
import {CenteredSpinner} from '../common/CenteredSpinner';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import PublicIcon from '@mui/icons-material/Public';
import DoneIcon from '@mui/icons-material/Done';
import CloseIcon from '@mui/icons-material/Close';
import IconButton from '@mui/material/IconButton';
import {useSnackbar} from 'notistack';
import {TextField} from '@mui/material';
import Typography from '@mui/material/Typography';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import Checkbox from '@mui/material/Checkbox';
import Box from '@mui/material/Box';
import FormControlLabel from '@mui/material/FormControlLabel';
import Switch from '@mui/material/Switch';
import {
    TagsQuery,
    RemoveTagMutation,
    RemoveTagMutationVariables,
    UpdateTagMutation,
    UpdateTagMutationVariables,
    SetTagProfileOverrideMutation,
    SetTagProfileOverrideMutationVariables,
    MakeTagGlobalMutation,
    MakeTagGlobalMutationVariables,
} from '../gql/__generated__';
import {AddTagDialog} from './AddTagDialog';
import {CopyTagsDialog} from './CopyTagsDialog';
import {TagColorField} from './TagColorField';
import {isValidHexColor, normalizeHexColor} from './color';
import {TagChip} from '../common/TagChip';
import {handleError} from '../utils/errors';
import {ConfirmDialog} from '../common/ConfirmDialog';
import {useProfile} from '../provider/profile';

const useStyles = makeStyles((theme) => ({
    root: {
        paddingLeft: theme.spacing(2),
        paddingRight: theme.spacing(2),
        [theme.breakpoints.up('sm')]: {
            paddingLeft: theme.spacing(3),
            paddingRight: theme.spacing(3),
        },
        paddingTop: theme.spacing(3),
        paddingBottom: theme.spacing(3),
        textAlign: 'center',
        maxWidth: 1200,
        margin: '0 auto',
    },
    section: {
        textAlign: 'left',
        marginTop: theme.spacing(1),
    },
}));

interface EditState {
    key: string;
    newKey: string;
    color: string;
    globalColor: string;
    overrideColor: string;
    hasOverrideColor: boolean;
    hidden: boolean;
    description: string;
}

const emptyEdit: EditState = {
    key: '',
    newKey: '',
    color: '',
    globalColor: '',
    overrideColor: '',
    hasOverrideColor: false,
    hidden: false,
    description: '',
};

type MakeGlobalPreview = MakeTagGlobalMutation['makeTagGlobal'];

export const TagPage = () => {
    const classes = useStyles();
    const {active, profiles} = useProfile();
    const activeProfileId = typeof active === 'number' ? active : undefined;
    const {data, loading} = useQuery<TagsQuery>(gqlTag.Tags);
    const [removeTagConfirm, setRemoveTagConfirm] = React.useState('');
    const [selectedKeys, setSelectedKeys] = React.useState<string[]>([]);
    const [copyOpen, setCopyOpen] = React.useState(false);
    React.useEffect(() => {
        setSelectedKeys([]);
        setCopyOpen(false);
    }, [activeProfileId]);
    const refetch = {
        refetchQueries: [
            {query: gqlTag.Tags},
            {query: gqlDashboard.Dashboards},
            {query: gqlQuickAdd.QuickAddTagSets},
            {query: gqlQuickAdd.QuickStartPins},
        ],
    };
    const {enqueueSnackbar} = useSnackbar();
    const [removeTag] = useMutation<RemoveTagMutation, RemoveTagMutationVariables>(gqlTag.RemoveTag, refetch);
    const [editing, setEditing] = React.useState<EditState>(emptyEdit);
    const [addActive, setAddActive] = React.useState(false);
    const [updateTag] = useMutation<UpdateTagMutation, UpdateTagMutationVariables>(gqlTag.UpdateTag, refetch);
    const [setTagProfileOverride] = useMutation<SetTagProfileOverrideMutation, SetTagProfileOverrideMutationVariables>(
        gqlTag.SetTagProfileOverride,
        refetch
    );
    const [makeTagGlobal] = useMutation<MakeTagGlobalMutation, MakeTagGlobalMutationVariables>(gqlTag.MakeTagGlobal, refetch);
    const [makeGlobalPreview, setMakeGlobalPreview] = React.useState<{key: string; result: MakeGlobalPreview} | null>(null);
    if (loading || !data || !data.tags) {
        return <CenteredSpinner />;
    }
    const onClickDelete = () => {
        return removeTag({variables: {key: removeTagConfirm}})
            .then(() => enqueueSnackbar('tag deleted', {variant: 'success'}))
            .catch(handleError('Delete Tag', enqueueSnackbar));
    };

    const startMakeGlobal = (key: string) => {
        makeTagGlobal({variables: {key, dryRun: true}})
            .then((response) => {
                if (response.data?.makeTagGlobal) {
                    setMakeGlobalPreview({key, result: response.data.makeTagGlobal});
                }
            })
            .catch(handleError('Make Tag Global', enqueueSnackbar));
    };

    const confirmMakeGlobal = () => {
        if (!makeGlobalPreview) {
            return;
        }
        makeTagGlobal({variables: {key: makeGlobalPreview.key, dryRun: false}})
            .then(() => enqueueSnackbar('tag is now global', {variant: 'success'}))
            .catch(handleError('Make Tag Global', enqueueSnackbar));
    };

    const canCopy = activeProfileId !== undefined && profiles.length >= 2;
    const selectableKeys = canCopy ? data.tags.filter((tag) => !tag.global).map((tag) => tag.key) : [];
    const effectiveSelectedKeys = canCopy ? selectedKeys.filter((key) => selectableKeys.includes(key)) : [];
    const allSelected = selectableKeys.length > 0 && selectableKeys.every((key) => effectiveSelectedKeys.includes(key));
    const someSelected = selectableKeys.some((key) => effectiveSelectedKeys.includes(key));
    const toggleKey = (key: string) => {
        setSelectedKeys((current) => {
            const effective = current.filter((k) => selectableKeys.includes(k));
            return effective.includes(key) ? effective.filter((k) => k !== key) : [...effective, key];
        });
    };
    const toggleAll = () => {
        if (allSelected) {
            setSelectedKeys([]);
        } else {
            setSelectedKeys(selectableKeys);
        }
    };

    // eslint-disable-next-line sonarjs/cognitive-complexity, complexity
    const tags = data.tags.map((tag) => {
        const isEdited = editing.key === tag.key;
        const colorIsValid = tag.global ? isValidHexColor(editing.globalColor) : isValidHexColor(editing.color);
        const overrideColorIsValid = !editing.hasOverrideColor || isValidHexColor(editing.overrideColor);
        const onClickSubmit = () => {
            if (!colorIsValid) {
                return;
            }
            setEditing(emptyEdit);
            updateTag({
                variables: {
                    key: editing.key,
                    newKey: editing.newKey,
                    color: normalizeHexColor(tag.global ? editing.globalColor : editing.color),
                    description: editing.description,
                },
            })
                .then(() => enqueueSnackbar('tag edited', {variant: 'success'}))
                .catch(handleError('Edit Tag', enqueueSnackbar));
        };
        const onClickSaveOverride = () => {
            if (!overrideColorIsValid) {
                return;
            }
            setTagProfileOverride({
                variables: {
                    key: editing.key,
                    color: editing.hasOverrideColor ? normalizeHexColor(editing.overrideColor) : null,
                    hidden: editing.hidden,
                },
            })
                .then(() => {
                    setEditing(emptyEdit);
                    enqueueSnackbar('tag override saved', {variant: 'success'});
                })
                .catch(handleError('Edit Tag Override', enqueueSnackbar));
        };

        let descriptionDisplay: React.ReactNode = null;
        if (isEdited) {
            descriptionDisplay = (
                <TextField
                    value={editing.description}
                    onChange={(e) => setEditing({...editing, description: e.target.value})}
                    onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                            onClickSubmit();
                        }
                    }}
                    inputProps={{maxLength: 255}}
                    multiline
                    maxRows={3}
                    style={{minWidth: 128}}
                />
            );
        } else if (tag.description) {
            descriptionDisplay = (
                <Typography variant="body2" color="text.secondary">
                    {tag.description}
                </Typography>
            );
        }
        const startEdit = () => {
            const tagOverride =
                activeProfileId === undefined ? undefined : tag.overrides.find((o) => o.profileId === activeProfileId);
            setEditing({
                key: tag.key,
                newKey: tag.key,
                color: tag.color,
                globalColor: tag.globalColor ?? tag.color,
                overrideColor: tagOverride?.color ?? tag.globalColor ?? tag.color,
                hasOverrideColor: !!tagOverride?.color,
                hidden: tagOverride?.hidden ?? false,
                description: tag.description,
            });
        };
        const showProfileTagActions = !tag.global && activeProfileId !== undefined;
        const isHidden = tag.global && tag.hidden;
        return (
            <TableRow
                key={tag.global ? `global:${tag.key}` : `${tag.profileId}:${tag.key}`}
                style={{opacity: isHidden ? 0.6 : 1}}>
                {canCopy ? (
                    <TableCell padding="checkbox">
                        {!tag.global && showProfileTagActions ? (
                            <Checkbox
                                checked={effectiveSelectedKeys.includes(tag.key)}
                                onChange={() => toggleKey(tag.key)}
                                inputProps={{'aria-label': `Select ${tag.key}`}}
                            />
                        ) : null}
                    </TableCell>
                ) : null}
                <TableCell>
                    {isEdited ? (
                        <TextField
                            value={editing.newKey}
                            onChange={(e) => setEditing({...editing, newKey: e.target.value})}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter') {
                                    onClickSubmit();
                                }
                            }}
                            onSubmit={onClickSubmit}
                            style={{minWidth: 128}}
                        />
                    ) : (
                        <>
                            {tag.key}
                            {tag.global ? <Chip label="Global" size="small" style={{marginLeft: 8}} /> : null}
                            {isHidden ? <Chip label="Hidden in this profile" size="small" style={{marginLeft: 8}} /> : null}
                        </>
                    )}
                </TableCell>
                <TableCell style={{minWidth: 128}}>{descriptionDisplay}</TableCell>
                <TableCell style={{minWidth: 128}}>
                    {isEdited ? (
                        <>
                            {tag.global ? (
                                <>
                                    <div className={classes.section}>
                                        <Typography variant="subtitle2">All profiles</Typography>
                                        <TagColorField
                                            value={editing.globalColor}
                                            onChange={(c) => setEditing({...editing, globalColor: c})}
                                            onEnter={onClickSubmit}
                                        />
                                    </div>
                                    {activeProfileId !== undefined ? (
                                        <div className={classes.section}>
                                            <Typography variant="subtitle2">This profile</Typography>
                                            <TagColorField
                                                value={editing.overrideColor}
                                                onChange={(c) =>
                                                    setEditing({...editing, overrideColor: c, hasOverrideColor: true})
                                                }
                                                onEnter={onClickSaveOverride}
                                            />
                                            <div>
                                                <Button
                                                    size="small"
                                                    onClick={() => setEditing({...editing, hasOverrideColor: false})}>
                                                    Reset to global
                                                </Button>
                                            </div>
                                            <FormControlLabel
                                                control={
                                                    <Switch
                                                        checked={editing.hidden}
                                                        onChange={(e) => setEditing({...editing, hidden: e.target.checked})}
                                                        inputProps={{'aria-label': 'Hide in this profile'}}
                                                    />
                                                }
                                                label="Hide in this profile"
                                            />
                                        </div>
                                    ) : null}
                                </>
                            ) : (
                                <TagColorField
                                    value={editing.color}
                                    onChange={(c) => setEditing({...editing, color: c})}
                                    onEnter={onClickSubmit}
                                />
                            )}
                        </>
                    ) : (
                        <TagChip label={tag.color} color={tag.color} />
                    )}
                </TableCell>
                <TableCell align="right">{tag.usages}</TableCell>
                <TableCell align="right">
                    {isEdited ? (
                        <>
                            <IconButton onClick={onClickSubmit} title="Save" size="large" disabled={!colorIsValid}>
                                <DoneIcon />
                            </IconButton>
                            {tag.global && activeProfileId !== undefined ? (
                                <IconButton
                                    onClick={onClickSaveOverride}
                                    title="Save profile override"
                                    size="large"
                                    disabled={!overrideColorIsValid}>
                                    <DoneIcon />
                                </IconButton>
                            ) : null}
                            <IconButton onClick={() => setEditing(emptyEdit)} title="Cancel" size="large">
                                <CloseIcon />
                            </IconButton>
                        </>
                    ) : (
                        <>
                            {tag.global || showProfileTagActions ? (
                                <IconButton onClick={startEdit} title="Edit" size="large">
                                    <EditIcon />
                                </IconButton>
                            ) : null}
                            {showProfileTagActions ? (
                                <IconButton onClick={() => startMakeGlobal(tag.key)} title="Make global" size="large">
                                    <PublicIcon />
                                </IconButton>
                            ) : null}
                            {tag.global || showProfileTagActions ? (
                                <IconButton onClick={() => setRemoveTagConfirm(tag.key)} title="Delete" size="large">
                                    <DeleteIcon />
                                </IconButton>
                            ) : null}
                        </>
                    )}
                </TableCell>
            </TableRow>
        );
    });

    const removeTarget = data.tags.find((tag) => tag.key === removeTagConfirm);
    return (
        <Paper elevation={1} square={true} className={classes.root}>
            <Box style={{display: 'flex', gap: 8, marginBottom: 10}}>
                <Button color={'primary'} variant={'outlined'} size="small" onClick={() => setAddActive(true)} style={{flex: 1}}>
                    Create Tag
                </Button>
                {canCopy ? (
                    <Button
                        color={'primary'}
                        variant={'outlined'}
                        size="small"
                        disabled={effectiveSelectedKeys.length === 0}
                        onClick={() => setCopyOpen(true)}
                        style={{flex: 1}}>
                        Copy to profile…
                    </Button>
                ) : null}
            </Box>
            <Table>
                <TableHead>
                    <TableRow>
                        {canCopy ? (
                            <TableCell padding="checkbox">
                                <Checkbox
                                    checked={allSelected}
                                    indeterminate={someSelected && !allSelected}
                                    onChange={toggleAll}
                                    inputProps={{'aria-label': 'Select all tags'}}
                                />
                            </TableCell>
                        ) : null}
                        <TableCell>Key</TableCell>
                        <TableCell>Description</TableCell>
                        <TableCell>Color</TableCell>
                        <TableCell style={{width: 100}}>Usages</TableCell>
                        <TableCell style={{width: 150}} />
                    </TableRow>
                </TableHead>
                <TableBody>
                    {addActive ? <AddTagDialog initialName={''} open={true} close={() => setAddActive(false)} /> : null}
                    {copyOpen && activeProfileId !== undefined ? (
                        <CopyTagsDialog
                            selectedKeys={effectiveSelectedKeys}
                            activeProfileId={activeProfileId}
                            profiles={profiles}
                            close={() => setCopyOpen(false)}
                            onSuccess={(copied, skipped, targetName) => {
                                setSelectedKeys([]);
                                setCopyOpen(false);
                                const skippedText =
                                    skipped.length > 0 ? `; skipped ${skipped.length} already there: ${skipped.join(', ')}` : '';
                                enqueueSnackbar(`Copied ${copied.length} tag(s) to ${targetName}${skippedText}`, {
                                    variant: 'success',
                                });
                            }}
                        />
                    ) : null}
                    {tags}
                    {removeTagConfirm ? (
                        <ConfirmDialog
                            title={`Delete Tag ${removeTagConfirm}`}
                            fClose={() => setRemoveTagConfirm('')}
                            fOnSubmit={onClickDelete}>
                            {removeTarget?.global ? (
                                <>
                                    <b>This deletes the tag in all profiles</b> and removes it from every time entry in every
                                    profile.
                                </>
                            ) : (
                                <>
                                    <b>This operation cannot be undone.</b> Deleting the tag will remove all references in time
                                    spans.
                                </>
                            )}
                        </ConfirmDialog>
                    ) : null}
                    {makeGlobalPreview ? (
                        <ConfirmDialog
                            title={`Make Tag ${makeGlobalPreview.key} Global`}
                            fClose={() => setMakeGlobalPreview(null)}
                            fOnSubmit={confirmMakeGlobal}>
                            <>
                                This tag becomes global for all profiles.
                                {makeGlobalPreview.result.absorbed.length > 0 ? (
                                    <ul>
                                        {makeGlobalPreview.result.absorbed.map((absorbed) => (
                                            <li key={absorbed.profileId}>
                                                {absorbed.profileName}
                                                {absorbed.colorOverride ? ` keeps color ${absorbed.colorOverride}` : ''}
                                                {absorbed.descriptionDiffered ? ' (description differs)' : ''}
                                            </li>
                                        ))}
                                    </ul>
                                ) : (
                                    ' No same-key tags were found in other profiles.'
                                )}
                            </>
                        </ConfirmDialog>
                    ) : null}
                </TableBody>
            </Table>
        </Paper>
    );
};
