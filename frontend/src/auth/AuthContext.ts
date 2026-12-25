import { createContext, useContext } from "react";
import type { LoginRequest, RegisterRequest, Session } from "../api/types";

/**
 * Who is logged in, as the whole app sees it.
 *
 * "loading" only happens once, on page load, while GET /users/me is in flight.
 * Without it, a logged-in user who refreshes a protected page would be bounced
 * to /login for a split second before the answer came back.
 */
export type AuthState =
    { status: "loading"; user: null } | { status: "loggedIn"; user: Session } | { status: "loggedOut"; user: null };

export type AuthContextValue = AuthState & {
    login: (body: LoginRequest) => Promise<void>;
    register: (body: RegisterRequest) => Promise<void>;
    logout: () => Promise<void>;
    /**
     * Replace the stored user after a profile change. Ignored when that user is
     * no longer logged in (for example, a save answered after logout).
     */
    setUser: (user: Session) => void;
    /** Call when any request fails with a logged-out code (see isLoggedOutError). */
    markLoggedOut: () => void;
};

// Kept apart from AuthProvider.tsx so that file exports only a component,
// which Vite's fast refresh needs.
export const AuthContext = createContext<AuthContextValue | null>(null);

export function useAuth(): AuthContextValue {
    const ctx = useContext(AuthContext);
    if (!ctx) throw new Error("useAuth must be used inside <AuthProvider>");
    return ctx;
}
