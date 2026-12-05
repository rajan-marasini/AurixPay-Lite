import { apiRequest } from './http'
import type { Transaction } from '@/types/api'

export interface CreateTransferPayload {
  beneficiary_id: string
  amount: number
  description?: string
}

export function createTransfer(payload: CreateTransferPayload): Promise<Transaction> {
  return apiRequest<Transaction>('/api/v1/transfers', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}
