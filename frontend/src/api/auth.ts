import { request } from "./client";
import type { LoginRequest, RegisterRequest, Session } from "./types";

/** POST /auth/register: creates the account and logs it in (sets the cookie). */
export function register(body: RegisterRequest, signal?: AbortSignal): Promise<Session> {
    return request<Session>("POST", "/auth/register", { body, signal });
}

/** POST /auth/login: sets the cookie. Wrong username or password throws INVALID_CREDENTIALS. */
export function login(body: LoginRequest, signal?: AbortSignal): Promise<Session> {
    return request<Session>("POST", "/auth/login", { body, signal });
}

/** POST /auth/logout: clears the cookie. 204, so it resolves to undefined. */
export function logout(signal?: AbortSignal): Promise<void> {
    return request<void>("POST", "/auth/logout", { signal });
}
