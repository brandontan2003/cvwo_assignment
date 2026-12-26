import { AuthContext, type AuthContextValue, type AuthState } from "./AuthContext";
import * as authApi from "../api/auth";
import { getMe } from "../api/users";
import { isLoggedOutError } from "../api/errorMessages";
import type { LoginRequest, RegisterRequest, Session } from "../api/types";

import React, { useCallback, useEffect, useMemo, useState } from "react";

/**
 * Holds the logged-in user for the whole app.
 *
 * The token is an httpOnly cookie, so JavaScript can't read it to find out
 * whether we're logged in. The only way to know is to ask the server: on page
 * load we call GET /users/me once. 2xx means logged in; a logged-out error code
 * means not.
 */
const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
    const [state, setState] = useState<AuthState>({ status: "loading", user: null });

    useEffect(() => {
        const controller = new AbortController();
        getMe(controller.signal)
            .then((me) => setState({ status: "loggedIn", user: toSession(me) }))
            .catch((err: unknown) => {
                if (controller.signal.aborted) return; // StrictMode's first, cancelled run
                if (!isLoggedOutError(err)) {
                    // Server down or a 500: we can't tell, so treat as logged out.
                    // A protected page will send the user to /login, where a retry is one click.
                    console.error("Checking the session failed:", err);
                }
                setState({ status: "loggedOut", user: null });
            });
        return () => controller.abort();
    }, []);

    // Errors from login/register/logout are thrown to the caller (the form),
    // which knows where to show them. State only changes on success.
    const login = useCallback(async (body: LoginRequest) => {
        const session = await authApi.login(body);
        setState({ status: "loggedIn", user: session });
    }, []);

    const register = useCallback(async (body: RegisterRequest) => {
        const session = await authApi.register(body);
        setState({ status: "loggedIn", user: session });
    }, []);

    const logout = useCallback(async () => {
        await authApi.logout();
        setState({ status: "loggedOut", user: null });
    }, []);

    // A profile save can be answered after the user logged out. Only update when we're
    // still logged in as that same user, so a late answer can't log them back in.
    // The check is inside the functional update so it sees the latest state and
    // setUser stays stable.
    const setUser = useCallback(
        (user: Session) =>
            setState((current) =>
                current.status === "loggedIn" && current.user.userId === user.userId
                    ? { status: "loggedIn", user: toSession(user) }
                    : current,
            ),
        [],
    );

    const markLoggedOut = useCallback(() => setState({ status: "loggedOut", user: null }), []);

    // useMemo so consumers only re-render when something actually changed.
    const value = useMemo<AuthContextValue>(
        () => ({ ...state, login, register, logout, setUser, markLoggedOut }),
        [state, login, register, logout, setUser, markLoggedOut],
    );

    return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

// GET /users/me returns a User (with createdAt); login returns a Session. Store
// only the Session fields so the stored user has one shape whichever way it came.
function toSession(user: Session): Session {
    return { userId: user.userId, username: user.username, displayName: user.displayName };
}

export default AuthProvider;
