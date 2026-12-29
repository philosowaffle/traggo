import * as React from 'react';
import FormControl from '@mui/material/FormControl';
import FormControlLabel from '@mui/material/FormControlLabel';
import Checkbox from '@mui/material/Checkbox';
import InputLabel from '@mui/material/InputLabel';
import Select from '@mui/material/Select';
import {DashboardScope, InputDashboardScope} from '../gql/__generated__';
import {ProfileInfo} from '../provider/profile';

export interface DashboardScopeValue {
    scope: DashboardScope;
    profileId: number | '';
    profileIds: number[];
}

interface ScopeSelectorProps {
    value: DashboardScopeValue;
    onChange: (value: DashboardScopeValue) => void;
    profiles: ProfileInfo[];
    activeProfileId?: number;
}

export const initialDashboardScope = (activeProfileId?: number): DashboardScopeValue => ({
    scope: activeProfileId === undefined ? DashboardScope.AllProfiles : DashboardScope.Profile,
    profileId: activeProfileId ?? '',
    profileIds: [],
});

export const scopeValueFromDashboard = (
    dashboard: {scope: DashboardScope; profileId?: number | null; scopeProfileIds: number[]},
    activeProfileId?: number
): DashboardScopeValue => ({
    scope: dashboard.scope,
    profileId: dashboard.profileId ?? activeProfileId ?? '',
    profileIds: [...dashboard.scopeProfileIds],
});

export const toInputDashboardScope = (value: DashboardScopeValue): InputDashboardScope => {
    if (value.scope === DashboardScope.Profile) {
        return {scope: value.scope, profileId: value.profileId === '' ? null : value.profileId};
    }
    if (value.scope === DashboardScope.ChosenProfiles) {
        return {scope: value.scope, profileIds: value.profileIds};
    }
    return {scope: value.scope};
};

export const ScopeSelector: React.FC<ScopeSelectorProps> = ({value, onChange, profiles, activeProfileId}) => {
    const onScopeChange = (scope: DashboardScope) => {
        if (scope === DashboardScope.Profile) {
            onChange({
                ...value,
                scope,
                profileId: value.profileId === '' ? (activeProfileId ?? '') : value.profileId,
            });
            return;
        }
        onChange({...value, scope});
    };
    return (
        <>
            <FormControl fullWidth margin="dense">
                <InputLabel id="dashboard-scope-label">Scope</InputLabel>
                <Select
                    native
                    labelId="dashboard-scope-label"
                    label="Scope"
                    value={value.scope}
                    onChange={(e) => onScopeChange(e.target.value as DashboardScope)}
                    inputProps={{'aria-label': 'Dashboard scope'}}>
                    <option value={DashboardScope.Profile}>This profile</option>
                    <option value={DashboardScope.AllProfiles}>All profiles</option>
                    <option value={DashboardScope.ChosenProfiles}>Chosen profiles</option>
                </Select>
            </FormControl>
            {value.scope === DashboardScope.Profile ? (
                <FormControl fullWidth margin="dense">
                    <InputLabel id="dashboard-profile-label">Profile</InputLabel>
                    <Select
                        native
                        labelId="dashboard-profile-label"
                        label="Profile"
                        value={value.profileId === '' ? '' : String(value.profileId)}
                        onChange={(e) => onChange({...value, profileId: Number(e.target.value)})}
                        inputProps={{'aria-label': 'Dashboard profile'}}>
                        <option value="" disabled>
                            Select a profile
                        </option>
                        {profiles.map((profile) => (
                            <option key={profile.id} value={profile.id}>
                                {profile.name}
                            </option>
                        ))}
                    </Select>
                </FormControl>
            ) : null}
            {value.scope === DashboardScope.ChosenProfiles ? (
                <div style={{textAlign: 'left'}}>
                    {profiles.map((profile) => (
                        <FormControlLabel
                            key={profile.id}
                            control={
                                <Checkbox
                                    checked={value.profileIds.includes(profile.id)}
                                    onChange={(e) => {
                                        const next = e.target.checked
                                            ? [...value.profileIds, profile.id]
                                            : value.profileIds.filter((id) => id !== profile.id);
                                        onChange({...value, profileIds: Array.from(new Set(next))});
                                    }}
                                    inputProps={{'aria-label': `Scope profile ${profile.name}`}}
                                />
                            }
                            label={profile.name}
                        />
                    ))}
                </div>
            ) : null}
        </>
    );
};
