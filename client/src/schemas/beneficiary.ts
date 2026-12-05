import { z } from "zod";

export const beneficiarySchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Name must be at least 2 characters")
    .max(100, "Name must be 100 characters or fewer"),
  accountNumber: z
    .string()
    .trim()
    .min(6, "Account number must be at least 6 characters")
    .max(34, "Account number must be 34 characters or fewer"),
  bankName: z
    .string()
    .trim()
    .min(2, "Bank name must be at least 2 characters")
    .max(100, "Bank name must be 100 characters or fewer"),
});

export type BeneficiaryInput = z.infer<typeof beneficiarySchema>;
