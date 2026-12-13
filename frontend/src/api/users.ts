import { request } from "./client";
import type { UpdateMeRequest, User } from "./types";

/** GET /users/me: who is logged in. Throws NOT_LOGGED_IN, SESSION_EXPIRED or ACCOUNT_NOT_FOUND if nobody is. */
export function getMe(signal?: AbortSignal): Promise<User> {
    return request<User>("GET", "/users/me", { signal });
}

/** PATCH /users/me: partial update. Fields left out of `body` are not changed. */
export function updateMe(body: UpdateMeRequest, signal?: AbortSignal): Promise<User> {
    return request<User>("PATCH", "/users/me", { body, signal });
}

/** GET /users/{userId} */
export function getUser(userId: string, signal?: AbortSignal): Promise<User> {
    return request<User>("GET", `/users/${encodeURIComponent(userId)}`, { signal });
}
