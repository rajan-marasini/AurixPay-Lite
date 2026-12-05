import type { z } from "zod";

export function mapZodErrors<T extends Record<string, string>>(
  issues: z.core.$ZodIssue[],
  target: T
): void {
  for (const key of Object.keys(target) as Array<keyof T>) {
    target[key] = "" as T[keyof T];
  }

  for (const issue of issues) {
    const field = issue.path[0];
    if (typeof field === "string" && field in target && !target[field]) {
      target[field as keyof T] = issue.message as T[keyof T];
    }
  }
}
