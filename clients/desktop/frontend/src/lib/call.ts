import { failure } from "./toasts.svelte";

export const errorMessage = (error: unknown) => (error instanceof Error ? error.message : String(error));

/**
 * Runs a binding. A rejection becomes an error toast and gives undefined; a
 * cancelled call is silent. A call without a value gives true. Buttons track
 * the busy state of the promise their handler returns.
 */
export async function call<T>(run: () => Promise<T>): Promise<(T extends void ? true : T) | undefined> {
  try {
    const value = await run();
    return (value ?? true) as T extends void ? true : T;
  } catch (error) {
    if (!(error instanceof Error && error.name === "CancelError")) failure(errorMessage(error));
    return undefined;
  }
}
