import type {GraphQLError, GraphQLFormattedError} from 'graphql';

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

/**
 * Whether a GraphQL error means the session is no longer authenticated.
 *
 * Prefers the stable `UNAUTHENTICATED` error code and falls back to the legacy message so
 * older servers keep working. `permission denied` and login failures are not session expiry.
 */
export const isUnauthenticated = (errors?: ReadonlyArray<GraphQLError | GraphQLFormattedError>): boolean =>
    !!errors && errors.some((e) => e.extensions?.code === 'UNAUTHENTICATED' || e.message === 'you need to login');
