import { useLocation } from "react-router-dom";

/**
 * Where to go after logging in: the page RequireAuth bounced the user from, or
 * "/". Only same-site paths are accepted, so a crafted link can't send a user
 * to another site after they log in.
 */
export function useRedirectTarget(): string {
    const location = useLocation();
    const from = (location.state as { from?: unknown } | null)?.from;
    if (typeof from === "string" && from.startsWith("/") && !from.startsWith("//")) return from;
    return "/";
}
