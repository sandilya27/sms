import { useState } from "react";
import { ApiError } from "./api";

/** Runs a form's submit, tracking progress and the API's errors. */
export function useSubmit(submit: (values: Record<string, string>, form: HTMLFormElement) => Promise<unknown>) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    setPending(true);
    setError(null);
    await submit(Object.fromEntries(new FormData(form)) as Record<string, string>, form).catch((e) => {
      setError(e instanceof ApiError ? e : new ApiError(0, "Something went wrong. Try again."));
    });
    setPending(false);
  }

  return { onSubmit, pending, message: error?.message, fields: error?.fields ?? {} };
}
