// Mirrors backend/internal/validation/users.go so the user sees a mistake
// before submitting. The server still checks everything: these are a
// convenience, not a guarantee. If the rules change in Go, change them here.
import { isAllowedName } from "../text/characters";

export const MIN_USERNAME = 1;
export const MAX_USERNAME = 30;
export const MAX_DISPLAY_NAME = 50;
export const MIN_PASSWORD = 15;
export const MAX_PASSWORD = 64;
const MAX_PASSWORD_BYTES = 72; // bcrypt ignores everything past 72 bytes

/** Each returns an error message, or null when the value is fine. */

export function checkUsername(raw: string): string | null {
    const username = raw.trim(); // the server trims too
    const n = [...username].length; // characters, not UTF-16 units, like Go's RuneCount
    if (n < MIN_USERNAME || n > MAX_USERNAME) return `Username must be ${MIN_USERNAME}-${MAX_USERNAME} characters.`;
    if (!isAllowedName(username)) return "Username can't contain emoji or invisible characters.";
    return null;
}

export function checkPassword(password: string): string | null {
    const n = [...password].length;
    if (n < MIN_PASSWORD || n > MAX_PASSWORD) return `Password must be ${MIN_PASSWORD}-${MAX_PASSWORD} characters.`;
    if (new TextEncoder().encode(password).length > MAX_PASSWORD_BYTES) {
        return `Password must be at most ${MAX_PASSWORD_BYTES} bytes; emoji and non-Latin letters take more than one byte.`;
    }
    return null;
}

/** A blank display name is valid: the field is optional and can be cleared. */
export function checkDisplayName(raw: string): string | null {
    const displayName = raw.trim();
    if ([...displayName].length > MAX_DISPLAY_NAME) {
        return `Display name must be at most ${MAX_DISPLAY_NAME} characters.`;
    }
    if (!isAllowedName(displayName)) return "Display name can't contain emoji or invisible characters.";
    return null;
}

/** "" or whitespace means "no display name", which the API wants as null. */
export function displayNameOrNull(raw: string): string | null {
    const trimmed = raw.trim();
    return trimmed === "" ? null : trimmed;
}
