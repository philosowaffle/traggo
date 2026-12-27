import * as React from 'react';
import {useApolloClient, useMutation, useQuery} from '@apollo/client';
import {useLocation, useNavigate} from 'react-router';
import * as gqlProfile from '../gql/profile';
import {ProfilesQuery, SetLastProfileMutation, SetLastProfileMutationVariables} from '../gql/__generated__';
import {CenteredSpinner} from '../common/CenteredSpinner';
import {setProfileHeader} from './profileHeader';

export type ProfileSelection = number | 'all';

export interface ProfileInfo {
    id: number;
    name: string;
    timeSpanCount: number;
}

export interface ProfileContextValue {
    active: ProfileSelection;
    profiles: ProfileInfo[];
    switchTo: (profile: ProfileSelection) => void;
}

export const ProfileContext = React.createContext<ProfileContextValue>({
    active: 1,
    profiles: [],
    switchTo: () => undefined,
});

export const useProfile = (): ProfileContextValue => React.useContext(ProfileContext);

interface ProfileProviderProps {
    lastProfileId?: number | null;
}

export const ProfileProvider: React.FC<React.PropsWithChildren<ProfileProviderProps>> = ({lastProfileId, children}) => {
    const client = useApolloClient();
    const navigate = useNavigate();
    const location = useLocation();
    const {data, loading, error} = useQuery<ProfilesQuery>(gqlProfile.Profiles);
    const [selected, setSelected] = React.useState<ProfileSelection | null>(null);
    const [setLastProfile] = useMutation<SetLastProfileMutation, SetLastProfileMutationVariables>(gqlProfile.SetLastProfile, {
        fetchPolicy: 'no-cache',
    });

    const profiles: ProfileInfo[] = (data?.profiles || []).map((p) => ({
        id: p.id,
        name: p.name,
        timeSpanCount: p.timeSpanCount,
    }));

    let active: ProfileSelection = selected ?? 'all';
    if (selected === null) {
        if (lastProfileId && profiles.some((p) => p.id === lastProfileId)) {
            active = lastProfileId;
        } else if (profiles.length > 0) {
            active = profiles[0].id;
        }
    } else if (selected === 'all') {
        if (profiles.length === 1) {
            active = profiles[0].id;
        }
    } else if (!profiles.some((p) => p.id === selected)) {
        active = profiles.length > 0 ? profiles[0].id : 'all';
    }

    React.useEffect(() => {
        if (selected !== null && active !== selected) {
            setSelected(active);
        }
    }, [selected, active]);

    React.useEffect(
        () => () => {
            setProfileHeader('');
        },
        []
    );

    const switchTo = React.useCallback(
        (next: ProfileSelection) => {
            if (next === active && profiles.length > 0) {
                return;
            }
            setSelected(next);
            setProfileHeader(String(next));
            if (next !== 'all') {
                setLastProfile({variables: {id: next}}).catch(() => undefined);
            }
            if (location.pathname.startsWith('/dashboard/')) {
                navigate('/timesheet/list');
            }
            client.resetStore().catch(() => undefined);
        },
        [active, profiles.length, setLastProfile, location.pathname, navigate, client]
    );

    const value = React.useMemo<ProfileContextValue>(() => ({active, profiles, switchTo}), [active, profiles, switchTo]);

    if (loading && !data) {
        return <CenteredSpinner />;
    }
    if (error || !data) {
        return <CenteredSpinner />;
    }

    // Set synchronously during render so children only see the data for this profile on their first query.
    setProfileHeader(String(active));

    return <ProfileContext.Provider value={value}>{children}</ProfileContext.Provider>;
};
