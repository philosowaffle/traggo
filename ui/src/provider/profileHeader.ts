let profileHeader = '';

/** Set the value sent as X-Traggo-Profile on every GraphQL operation without an explicit override. */
export const setProfileHeader = (value: string): void => {
    profileHeader = value;
};

/** The profile header value for the current selection, or '' when none is set yet. */
export const getProfileHeader = (): string => profileHeader;

export const profileHeaders = (profile: number | string): Record<string, string> => ({
    'X-Traggo-Profile': String(profile),
});
