import * as React from 'react';
import {useApolloClient, useMutation} from '@apollo/client';
import {useSnackbar} from 'notistack';
import Alert from '@mui/material/Alert';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import FormControl from '@mui/material/FormControl';
import InputLabel from '@mui/material/InputLabel';
import Select from '@mui/material/Select';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';
import * as gqlMerge from '../gql/merge';
import {
    AccountMergeResultFieldsFragment,
    InputProfileMergeMapping,
    MergeUsersMutation,
    MergeUsersMutationVariables,
} from '../gql/__generated__';
import {DialogCancelButton, DialogConfirmButton} from '../common/DialogButtons';
import {useOidcInfo} from '../login/oidc';
import {handleError} from '../utils/errors';

export interface MergeUserOption {
    id: number;
    name: string;
}

interface MergeAccountDialogProps {
    open: boolean;
    /** Users the source and target can be picked from. */
    users?: MergeUserOption[];
    /** Preselect this user as the source. */
    initialSourceId?: number;
    close: () => void;
    /** Called after a successful merge so the parent can refresh its data. */
    onMerged?: () => void;
}

type MappingPlan = {
    sourceProfileId: number;
    targetProfileId: number | null;
    newProfileName: string;
};

type Step = 'credentials' | 'preview' | 'done';

const toMappings = (plan: MappingPlan[]): InputProfileMergeMapping[] =>
    plan.map((m) =>
        m.targetProfileId === null
            ? {sourceProfileId: m.sourceProfileId, newProfileName: m.newProfileName}
            : {sourceProfileId: m.sourceProfileId, targetProfileId: m.targetProfileId}
    );

const countLabel = (count: number, singular: string, plural: string) => `${count} ${count === 1 ? singular : plural}`;

const MergeSummary: React.FC<{result: AccountMergeResultFieldsFragment; done: boolean}> = ({result, done}) => (
    <>
        <DialogContentText>
            {done
                ? `${result.sourceUsername} was merged into ${result.targetUsername}.`
                : `${result.timeSpans} time entries, ${result.tags} tags, ${result.dashboards} dashboards and ${result.quickAddTagSets} quick-add sets will move.`}
        </DialogContentText>
        {result.profiles.map((profile) => (
            <div key={profile.sourceProfileId} style={{marginTop: 12}}>
                <Typography variant="subtitle2">
                    {profile.sourceProfileName} → {profile.targetProfileName}
                    {profile.newProfile ? ' (new profile)' : ''}
                </Typography>
                <Typography variant="body2">
                    {countLabel(profile.timeSpans, 'entry', 'entries')}, {countLabel(profile.tags, 'tag', 'tags')},{' '}
                    {countLabel(profile.dashboards, 'dashboard', 'dashboards')},{' '}
                    {countLabel(profile.quickAddTagSets, 'quick-add set', 'quick-add sets')}
                </Typography>
                {profile.conflictingTagKeys.length > 0 ? (
                    <Typography variant="body2">
                        Conflicting tag keys (destination definition kept): {profile.conflictingTagKeys.join(', ')}
                    </Typography>
                ) : null}
                {profile.renamedDashboards.map((rename) => (
                    <Typography variant="body2" key={`dashboard-${rename.from}`}>
                        Dashboard renamed: {rename.from} → {rename.to}
                    </Typography>
                ))}
                {profile.renamedQuickAddTagSets.map((rename) => (
                    <Typography variant="body2" key={`quick-add-${rename.from}`}>
                        Quick-add set renamed: {rename.from} → {rename.to}
                    </Typography>
                ))}
            </div>
        ))}
        <div style={{marginTop: 12}}>
            <Typography variant="subtitle2">Global</Typography>
            <Typography variant="body2">
                {countLabel(result.globalTags, 'global tag', 'global tags')},{' '}
                {countLabel(result.globalDashboards, 'global dashboard', 'global dashboards')}
            </Typography>
            {result.conflictingGlobalTagKeys.length > 0 ? (
                <Typography variant="body2">
                    Conflicting global tag keys (destination definition kept): {result.conflictingGlobalTagKeys.join(', ')}
                </Typography>
            ) : null}
            {result.renamedGlobalDashboards.map((rename) => (
                <Typography variant="body2" key={`global-dashboard-${rename.from}`}>
                    Global dashboard renamed: {rename.from} → {rename.to}
                </Typography>
            ))}
        </div>
        <DialogContentText style={{marginTop: 12}}>
            {done
                ? `${result.sourceUsername} has been deleted; ${countLabel(result.devicesRevoked, 'device/API token was', 'devices/API tokens were')} revoked; its settings were not kept.`
                : `${result.sourceUsername} will be deleted; ${countLabel(result.devicesRevoked, 'device/API token', 'devices/API tokens')} revoked; settings not kept.`}
        </DialogContentText>
    </>
);

interface CredentialsStepProps {
    users: MergeUserOption[];
    sourceUserId: number | '';
    setSourceUserId: (value: number | '') => void;
    targetUserId: number | '';
    setTargetUserId: (value: number | '') => void;
    canSubmit: boolean;
    submitting: boolean;
    onSubmit: (e: React.FormEvent) => void;
    onClose: () => void;
}

const CredentialsStep: React.FC<CredentialsStepProps> = ({
    users,
    sourceUserId,
    setSourceUserId,
    targetUserId,
    setTargetUserId,
    canSubmit,
    submitting,
    onSubmit,
    onClose,
}) => {
    const targetOptions = users.filter((u) => u.id !== sourceUserId);
    return (
        <form onSubmit={onSubmit} noValidate autoComplete="off">
            <DialogContent>
                <FormControl fullWidth margin="dense">
                    <InputLabel id="merge-source-label" shrink>
                        Source account
                    </InputLabel>
                    <Select
                        native
                        displayEmpty
                        labelId="merge-source-label"
                        label="Source account"
                        value={sourceUserId}
                        onChange={(e) => setSourceUserId(Number(e.target.value))}
                        inputProps={{'aria-label': 'Source account'}}>
                        <option value="" disabled>
                            Select an account
                        </option>
                        {users.map((u) => (
                            <option key={u.id} value={u.id}>
                                {u.name}
                            </option>
                        ))}
                    </Select>
                </FormControl>
                <FormControl fullWidth margin="dense">
                    <InputLabel id="merge-target-label" shrink>
                        Target account
                    </InputLabel>
                    <Select
                        native
                        displayEmpty
                        labelId="merge-target-label"
                        label="Target account"
                        value={targetUserId}
                        onChange={(e) => setTargetUserId(Number(e.target.value))}
                        inputProps={{'aria-label': 'Target account'}}>
                        <option value="" disabled>
                            Select an account
                        </option>
                        {targetOptions.map((u) => (
                            <option key={u.id} value={u.id}>
                                {u.name}
                            </option>
                        ))}
                    </Select>
                </FormControl>
            </DialogContent>
            <DialogActions>
                <DialogCancelButton onClick={onClose}>Cancel</DialogCancelButton>
                <DialogConfirmButton type="submit" disabled={!canSubmit || submitting}>
                    Continue
                </DialogConfirmButton>
            </DialogActions>
        </form>
    );
};

export const MergeAccountDialog: React.FC<MergeAccountDialogProps> = ({open, users = [], initialSourceId, close, onMerged}) => {
    const client = useApolloClient();
    const {enqueueSnackbar} = useSnackbar();
    const oidc = useOidcInfo();
    const [mergeUsers] = useMutation<MergeUsersMutation, MergeUsersMutationVariables>(gqlMerge.MergeUsers);

    const [step, setStep] = React.useState<Step>('credentials');
    const [sourceUserId, setSourceUserId] = React.useState<number | ''>(initialSourceId ?? '');
    const [targetUserId, setTargetUserId] = React.useState<number | ''>('');
    const [preview, setPreview] = React.useState<AccountMergeResultFieldsFragment | null>(null);
    const [finalResult, setFinalResult] = React.useState<AccountMergeResultFieldsFragment | null>(null);
    const [plan, setPlan] = React.useState<MappingPlan[]>([]);
    const [submitting, setSubmitting] = React.useState(false);
    const requestSeq = React.useRef(0);

    const canSubmitCredentials = sourceUserId !== '' && targetUserId !== '';

    const execute = React.useCallback(
        (dryRun: boolean, mappings: InputProfileMergeMapping[]): Promise<AccountMergeResultFieldsFragment> => {
            return mergeUsers({
                variables: {sourceId: Number(sourceUserId), targetId: Number(targetUserId), mappings, dryRun},
            }).then((response) => {
                if (!response.data) {
                    throw new Error('empty merge response');
                }
                return response.data.mergeUsers;
            });
        },
        [mergeUsers, sourceUserId, targetUserId]
    );

    const refreshPreview = React.useCallback(
        (nextPlan: MappingPlan[]) => {
            const seq = ++requestSeq.current;
            setSubmitting(true);
            execute(true, toMappings(nextPlan))
                .then((result) => {
                    if (seq === requestSeq.current) {
                        setPreview(result);
                    }
                })
                .catch(handleError('Merge Account', enqueueSnackbar))
                .finally(() => {
                    if (seq === requestSeq.current) {
                        setSubmitting(false);
                    }
                });
        },
        [execute, enqueueSnackbar]
    );

    const startPreview = (e?: React.FormEvent) => {
        e?.preventDefault();
        if (!canSubmitCredentials) {
            return;
        }
        const seq = ++requestSeq.current;
        setSubmitting(true);
        execute(true, [])
            .then((result) => {
                if (seq !== requestSeq.current) {
                    return;
                }
                setPreview(result);
                setPlan(
                    result.profiles.map((p) => ({
                        sourceProfileId: p.sourceProfileId,
                        targetProfileId: p.newProfile ? null : (p.targetProfileId ?? null),
                        newProfileName: p.targetProfileName,
                    }))
                );
                setStep('preview');
            })
            .catch(handleError('Merge Account', enqueueSnackbar))
            .finally(() => {
                if (seq === requestSeq.current) {
                    setSubmitting(false);
                }
            });
    };

    const changeDestination = (index: number, value: string) => {
        const next = plan.map((m, i) => {
            if (i !== index) {
                return m;
            }
            return value === 'new' ? {...m, targetProfileId: null} : {...m, targetProfileId: Number(value)};
        });
        setPlan(next);
        refreshPreview(next);
    };

    const changeNewProfileName = (index: number, value: string) => {
        setPlan(plan.map((m, i) => (i === index ? {...m, newProfileName: value} : m)));
    };

    const confirmMerge = () => {
        if (submitting) {
            return;
        }
        setSubmitting(true);
        execute(false, toMappings(plan))
            .then((result) => {
                setFinalResult(result);
                setStep('done');
                enqueueSnackbar('account merged', {variant: 'success'});
                client.refetchQueries({include: ['Profiles']}).catch(() => undefined);
                onMerged?.();
            })
            .catch(handleError('Merge Account', enqueueSnackbar))
            .finally(() => setSubmitting(false));
    };

    const sourceName = preview?.sourceUsername ?? users.find((u) => u.id === sourceUserId)?.name ?? '';

    return (
        <Dialog open={open} onClose={close} fullWidth maxWidth="md">
            <DialogTitle>Merge user account</DialogTitle>
            {step === 'credentials' ? (
                <CredentialsStep
                    users={users}
                    sourceUserId={sourceUserId}
                    setSourceUserId={setSourceUserId}
                    targetUserId={targetUserId}
                    setTargetUserId={setTargetUserId}
                    canSubmit={canSubmitCredentials}
                    submitting={submitting}
                    onSubmit={startPreview}
                    onClose={close}
                />
            ) : null}
            {step === 'preview' && preview ? (
                <>
                    <DialogContent>
                        <MergeSummary result={preview} done={false} />
                        {plan.map((m, index) => {
                            const result = preview.profiles.find((p) => p.sourceProfileId === m.sourceProfileId);
                            const sourceProfileName = result?.sourceProfileName ?? `Profile ${m.sourceProfileId}`;
                            return (
                                <div key={m.sourceProfileId} style={{marginTop: 16}}>
                                    <FormControl fullWidth margin="dense">
                                        <InputLabel id={`merge-destination-${m.sourceProfileId}`}>
                                            Destination for {sourceProfileName}
                                        </InputLabel>
                                        <Select
                                            native
                                            labelId={`merge-destination-${m.sourceProfileId}`}
                                            label={`Destination for ${sourceProfileName}`}
                                            value={m.targetProfileId === null ? 'new' : String(m.targetProfileId)}
                                            onChange={(e) => changeDestination(index, e.target.value)}
                                            inputProps={{'aria-label': `Destination for ${sourceProfileName}`}}>
                                            <option value="new">New profile</option>
                                            {preview.targetProfiles.map((p) => (
                                                <option key={p.id} value={String(p.id)}>
                                                    {p.name}
                                                </option>
                                            ))}
                                        </Select>
                                    </FormControl>
                                    {m.targetProfileId === null ? (
                                        <TextField
                                            margin="dense"
                                            fullWidth
                                            label="New profile name"
                                            value={m.newProfileName}
                                            onChange={(e) => changeNewProfileName(index, e.target.value)}
                                            onBlur={() => refreshPreview(plan)}
                                            onKeyDown={(e) => {
                                                if (e.key === 'Enter') {
                                                    e.preventDefault();
                                                    refreshPreview(plan);
                                                }
                                            }}
                                            inputProps={{'aria-label': `New profile name for ${sourceProfileName}`}}
                                        />
                                    ) : null}
                                </div>
                            );
                        })}
                        {oidc?.enabled ? (
                            <Alert severity="warning" style={{marginTop: 16}}>
                                If {sourceName} signs in with SSO, that sign-in will no longer reach this data.
                            </Alert>
                        ) : null}
                    </DialogContent>
                    <DialogActions>
                        <DialogCancelButton onClick={close}>Cancel</DialogCancelButton>
                        <DialogConfirmButton destructive onClick={confirmMerge} disabled={submitting}>
                            Confirm merge
                        </DialogConfirmButton>
                    </DialogActions>
                </>
            ) : null}
            {step === 'done' && finalResult ? (
                <>
                    <DialogContent>
                        <MergeSummary result={finalResult} done={true} />
                    </DialogContent>
                    <DialogActions>
                        <DialogConfirmButton onClick={close}>Close</DialogConfirmButton>
                    </DialogActions>
                </>
            ) : null}
        </Dialog>
    );
};
