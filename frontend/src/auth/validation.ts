// Mirrors backend/internal/validation/users.go so the user sees a mistake
// before submitting. The server still checks everything: these are a
// convenience, not a guarantee. If the rules change in Go, change them here.

export const MIN_USERNAME = 3;
export const MAX_USERNAME = 30;
export const MAX_DISPLAY_NAME = 50;
export const MIN_PASSWORD = 8;
const MAX_PASSWORD_BYTES = 72; // bcrypt ignores everything past 72 bytes

/** Each returns an error message, or null when the value is fine. */

export function checkUsername(raw: string): string | null {
    const username = raw.trim(); // the server trims too
    const n = [...username].length; // characters, not UTF-16 units, like Go's RuneCount
    if (n < MIN_USERNAME || n > MAX_USERNAME) return `Username must be ${MIN_USERNAME}-${MAX_USERNAME} characters.`;
    if (!/^[A-Za-z0-9_]+$/.test(username)) return "Username may only contain letters, digits and underscores.";
    return null;
}

export function checkPassword(password: string): string | null {
    if ([...password].length < MIN_PASSWORD) return `Password must be at least ${MIN_PASSWORD} characters.`;
    if (new TextEncoder().encode(password).length > MAX_PASSWORD_BYTES) return "Password is too long.";
    return null;
}

export function checkDisplayName(raw: string): string | null {
    if ([...raw.trim()].length > MAX_DISPLAY_NAME) {
        return `Display name must be at most ${MAX_DISPLAY_NAME} characters.`;
    }
    return null;
}

/** "" or whitespace means "no display name", which the API wants as null. */
export function displayNameOrNull(raw: string): string | null {
    const trimmed = raw.trim();
    return trimmed === "" ? null : trimmed;
}
