// Errors as the bundle shows them: an Error's message when it has one, and
// any other value as its text.

/** errorMessage is an error's message, or the value as text. */
export function errorMessage(err: unknown): string {
  return err instanceof Error && err.message ? err.message : String(err);
}
