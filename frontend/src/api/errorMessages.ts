import { isApiError } from "./client";
import type { ErrorCode } from "./types";

/**
 * What the UI says for each code. `null` means "show the server's
 * errorMessage": use it where the server's text is more specific than anything
 * we could write here (validation says which field is wrong).
 *
 * `satisfies Record<ErrorCode, ...>` makes the compiler fail if a code in
 * types.ts has no entry here.
 */
const MESSAGES = {
    INVALID_REQUEST_BODY: "Something went wrong sending your request. Please refresh and try again.",
    REQUEST_BODY_TOO_LARGE: "That's too long. Please shorten it and try again.",
    VALIDATION_FAILED: null,
    INTERNAL_ERROR: "Something went wrong on our side. Please try again.",
    INVALID_PAGINATION: "That page doesn't exist.",
    NOT_FOUND: "That page doesn't exist.",
    METHOD_NOT_ALLOWED: "Something went wrong. Please try again.",
    CROSS_ORIGIN_REQUEST: "Something went wrong sending your request. Please refresh and try again.",
    NOT_LOGGED_IN: "Please log in to continue.",
    SESSION_EXPIRED: "Your session has expired. Please log in again.",
    INVALID_CREDENTIALS: "Invalid username or password",
    ACCOUNT_NOT_FOUND: "This account no longer exists.",
    USERNAME_TAKEN: "Username already exists",
    INVALID_USER_ID: "That user link is broken.",
    USER_NOT_FOUND: "That user doesn't exist.",
    NETWORK_ERROR: "Can't reach the server. Check your connection and try again.",
    UNEXPECTED_RESPONSE: "Something went wrong. Please try again.",
} satisfies Record<ErrorCode, string | null>;

const FALLBACK = "Something went wrong. Please try again.";

/** Turns anything a request can throw into one line to show the user. */
export function errorMessage(err: unknown): string {
    if (!isApiError(err)) return FALLBACK;
    const known = (MESSAGES as Record<string, string | null | undefined>)[err.code];
    if (typeof known === "string") return known;
    // null (use server text on purpose) or a code this file doesn't know yet.
    return err.message || FALLBACK;
}

/** True for the codes that mean "nobody is logged in": send the user to the login page. */
export function isLoggedOutError(err: unknown): boolean {
    return (
        isApiError(err) &&
        (err.code === "NOT_LOGGED_IN" || err.code === "SESSION_EXPIRED" || err.code === "ACCOUNT_NOT_FOUND")
    );
}
