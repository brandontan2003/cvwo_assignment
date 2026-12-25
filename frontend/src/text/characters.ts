// Mirrors backend/internal/validation/characters.go. \uFE0F stays first: later in
// the list, it fails the lint rule no-misleading-character-class.
const EMOJI =
    /[\uFE0F\u20E3\u231A\u231B\u23E9-\u23F3\u25FD\u25FE\u2600-\u27BF\u2B1B\u2B1C\u2B50-\u2B55\u{1F000}-\u{1FAFF}]/u;
const PRINTABLE = /[\p{L}\p{M}\p{N}\p{P}\p{S}]/u;
const HIDDEN = /[\u{16FE4}\p{Default_Ignorable_Code_Point}\u2800\u{13441}\u{13442}\u{1D159}]/u;

function isVisible(char: string): boolean {
    return PRINTABLE.test(char) && !HIDDEN.test(char);
}

export function hasEmoji(value: string): boolean {
    return EMOJI.test(value);
}

/** Usernames and display names: visible characters and plain spaces, no emoji. */
export function isAllowedName(value: string): boolean {
    return !hasEmoji(value) && [...value].every((char) => char === " " || isVisible(char));
}
