import type { ApiErrorBody, ErrorCode, PageParams } from "./types";

/**
 * Thrown by request() for every failure, so callers have exactly one thing to
 * catch. Branch on `code`, never on `status` or `message`: several different
 * failures share a status (login's INVALID_CREDENTIALS and an expired session
 * are both 401), and messages are for humans and may change.
 */
export class ApiError extends Error {
    readonly status: number; // 0 when the request never got a response
    readonly code: ErrorCode | (string & {}); // `string & {}` keeps editor autocomplete for known codes

    constructor(status: number, code: ErrorCode | (string & {}), message: string) {
        super(message);
        this.name = "ApiError";
        this.status = status;
        this.code = code;
    }
}

export function isApiError(err: unknown): err is ApiError {
    return err instanceof ApiError;
}

type Method = "GET" | "POST" | "PATCH" | "PUT" | "DELETE";

type RequestOptions = {
    body?: unknown; // sent as JSON
    query?: Record<string, string | number | undefined>; // undefined values are left out
    signal?: AbortSignal; // pass one from useEffect so you can cancel on unmount
};

const API_BASE = "/api";

/**
 * Calls the backend and returns the unwrapped `result`.
 *
 *   const me = await request<User>("GET", "/users/me");
 *
 * - 2xx with a body: returns body.result.
 * - 204 No Content: returns undefined, so type those calls as request<void>.
 * - anything else: throws ApiError.
 */
export async function request<T>(method: Method, path: string, options: RequestOptions = {}): Promise<T> {
    const { body, query, signal } = options;

    let response: Response;
    try {
        response = await fetch(API_BASE + path + toQueryString(query), {
            method,
            credentials: "include", // send the httpOnly access_token cookie
            headers: body === undefined ? undefined : { "Content-Type": "application/json" },
            body: body === undefined ? undefined : JSON.stringify(body),
            signal,
        });
    } catch (err) {
        // Let a cancelled request stay an AbortError, so callers can ignore it.
        if (err instanceof DOMException && err.name === "AbortError") throw err;
        // fetch only throws when there is no response at all: offline, DNS, server down.
        throw new ApiError(0, "NETWORK_ERROR", "Could not reach the server.");
    }

    if (response.status === 204) {
        return undefined as T;
    }

    // Read the body once, then parse it ourselves, so a non-JSON body (a proxy's
    // HTML error page) becomes an ApiError instead of a SyntaxError.
    const text = await response.text();
    const parsed = parseJson(text);

    if (response.ok) {
        if (!isObject(parsed) || !("result" in parsed)) {
            throw new ApiError(response.status, "UNEXPECTED_RESPONSE", "The server sent a response we didn't expect.");
        }
        return parsed.result as T;
    }

    if (isErrorBody(parsed)) {
        throw new ApiError(response.status, parsed.errorCode, parsed.errorMessage);
    }
    throw new ApiError(response.status, "UNEXPECTED_RESPONSE", `The server returned an error (${response.status}).`);
}

/** Turns PageParams into the query object request() takes. */
export function pageQuery(params: PageParams = {}): Record<string, number | undefined> {
    return { page: params.page, pageSize: params.pageSize };
}

function toQueryString(query: RequestOptions["query"]): string {
    if (!query) return "";
    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
        if (value !== undefined) params.set(key, String(value));
    }
    const qs = params.toString();
    return qs ? "?" + qs : "";
}

function parseJson(text: string): unknown {
    if (text === "") return undefined;
    try {
        return JSON.parse(text);
    } catch {
        return undefined;
    }
}

function isObject(value: unknown): value is Record<string, unknown> {
    return typeof value === "object" && value !== null;
}

function isErrorBody(value: unknown): value is ApiErrorBody {
    return isObject(value) && typeof value.errorCode === "string" && typeof value.errorMessage === "string";
}
