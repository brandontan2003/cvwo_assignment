// Types for the backend's JSON contract. Hand-written on purpose: the generated
// swagger.json has no `required` fields, no enum for errorCode, and Swagger 2.0
// cannot say "nullable", so generated types would be looser than these.
//
// Keep these in step with the Go structs named in each comment.

/** api.SuccessResponse[T]: every 2xx body with content. */
export type ApiSuccess<T> = {
    result: T;
};

/**
 * api.ErrorCode in backend/internal/api/errors.go. Add a code here when one is
 * added in Go. A code the frontend doesn't know yet still works: see
 * errorMessages.ts, which falls back to the server's errorMessage.
 */
export const SERVER_ERROR_CODES = [
    // Generic
    "INVALID_REQUEST_BODY",
    "REQUEST_BODY_TOO_LARGE",
    "VALIDATION_FAILED",
    "INTERNAL_ERROR",
    "INVALID_PAGINATION",
    "NOT_FOUND",
    "METHOD_NOT_ALLOWED",
    "CROSS_ORIGIN_REQUEST",
    // Auth
    "NOT_LOGGED_IN",
    "SESSION_EXPIRED",
    "INVALID_CREDENTIALS",
    "ACCOUNT_NOT_FOUND",
    // Users
    "USERNAME_TAKEN",
    "INVALID_USER_ID",
    "USER_NOT_FOUND",
] as const;

export type ServerErrorCode = (typeof SERVER_ERROR_CODES)[number];

/**
 * Codes the frontend makes up itself, for failures where the server never sent
 * an error body: the request didn't reach it, or the reply wasn't our JSON
 * (for example a proxy's HTML 502 page).
 */
export type ClientErrorCode = "NETWORK_ERROR" | "UNEXPECTED_RESPONSE";

export type ErrorCode = ServerErrorCode | ClientErrorCode;

/** api.ErrorResponse: every non-2xx body. */
export type ApiErrorBody = {
    errorCode: string; // a string, not ErrorCode: the server may send a code newer than this file
    errorMessage: string;
};

/** api.Page[T]: the `result` of every paginated list endpoint. */
export type Page<T> = {
    items: T[];
    page: number; // 1-based
    pageSize: number; // what was asked for, not items.length
    totalItems: number;
    totalPages: number; // 0 when there are no items
};

/** ?page=&pageSize= for list endpoints. Omit either to use the server default (1 and 20, max 100). */
export type PageParams = {
    page?: number;
    pageSize?: number;
};

/** users.UserResponse */
export type User = {
    userId: string; // UUID
    username: string;
    displayName: string | null;
    createdAt: string; // RFC 3339; convert with new Date(...) where you display it
};

/** auth.SessionResponse: returned by login and register. */
export type Session = {
    userId: string; // UUID
    username: string;
    displayName: string | null;
};

/** auth.RegisterRequest */
export type RegisterRequest = {
    username: string;
    displayName?: string | null;
    password: string;
};

/** auth.LoginRequest */
export type LoginRequest = {
    username: string;
    password: string;
};

/**
 * users.UpdateMeRequest, sent with PATCH: only the fields present change.
 * displayName: omitted leaves it unchanged; null or "" clears it.
 */
export type UpdateMeRequest = {
    displayName?: string | null;
};
