export type SessionUserId = number | null | undefined;

/**
 * Whether the Apollo session must be reset because the signed-in user changed.
 *
 * `undefined` means the current user is not known yet (loading/error), `null` means anonymous,
 * and a number is a signed-in user id. Only a transition away from a signed-in user resets the
 * session, so boot and the login of a new user keep their fresh client.
 */
export const shouldResetSession = (prev: SessionUserId, next: SessionUserId): boolean =>
    typeof prev === 'number' && next !== prev;
