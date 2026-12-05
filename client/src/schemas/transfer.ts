import { z } from 'zod'

export function createTransferSchema(availableBalance?: number) {
  return z.object({
    beneficiaryId: z
      .string()
      .trim()
      .min(1, 'Please select a beneficiary')
      .pipe(z.uuid('Invalid beneficiary selected')),
    amount: z
      .union([z.string(), z.number()])
      .transform((val) => String(val ?? '').trim())
      .pipe(
        z
          .string()
          .min(1, 'Amount is required')
          .refine((val) => !Number.isNaN(Number(val)) && Number(val) > 0, {
            message: 'Amount must be greater than zero',
          })
          .refine((val) => /^\d+(\.\d{1,2})?$/.test(val), {
            message: 'Amount can have at most 2 decimal places',
          })
          .transform((val) => Number(val))
          .refine(
            (num) =>
              availableBalance === undefined ||
              Math.round(num * 100) <= Math.round(availableBalance * 100),
            {
              message: 'Amount exceeds your available balance',
            },
          ),
      ),
    description: z
      .string()
      .trim()
      .max(255, 'Description must be 255 characters or fewer'),
  })
}
