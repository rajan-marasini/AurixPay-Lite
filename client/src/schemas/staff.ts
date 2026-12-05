import { z } from "zod";

const optionalAmount = z
  .union([z.string(), z.number()])
  .transform((val) => String(val ?? "").trim())
  .pipe(
    z
      .string()
      .refine((val) => val === "" || (!Number.isNaN(Number(val)) && Number(val) >= 0), {
        message: "Must be 0 or greater",
      })
      .transform((val) => (val === "" ? undefined : Number(val)))
  );

export const staffFilterSchema = z
  .object({
    status: z.enum(["", "completed", "flagged", "approved"]),
    from: z.string().trim(),
    to: z.string().trim(),
    minAmount: optionalAmount,
    maxAmount: optionalAmount,
  })
  .refine((data) => !data.from || !data.to || data.from <= data.to, {
    path: ["to"],
    message: "End date cannot be before start date",
  })
  .refine(
    (data) =>
      data.minAmount === undefined ||
      data.maxAmount === undefined ||
      data.minAmount <= data.maxAmount,
    {
      path: ["maxAmount"],
      message: "Max amount cannot be less than min amount",
    }
  );

export type StaffFilterParsed = z.infer<typeof staffFilterSchema>;
