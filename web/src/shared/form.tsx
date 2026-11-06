import { firstError } from "./schemas";

export function FieldError({
  touched,
  errors,
}: {
  touched: boolean;
  errors: unknown[];
}) {
  const error = touched ? firstError(errors) : "";
  return error ? (
    <small className="text-xs normal-case tracking-normal text-destructive">
      {error}
    </small>
  ) : null;
}
