import { apiRequest } from "./http";
import type { PaginatedResponse, Transaction } from "@/types/api";

export interface CreateTransferPayload {
  beneficiary_id: string;
  amount: number;
  description?: string;
}

export interface CustomerTransactionsQuery {
  page?: number;
  limit?: number;
  q?: string;
}

export function createTransfer(payload: CreateTransferPayload): Promise<Transaction> {
  return apiRequest<Transaction>("/api/v1/transfers", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function fetchCustomerTransactions(
  query: CustomerTransactionsQuery = {}
): Promise<PaginatedResponse<Transaction>> {
  const params = new URLSearchParams();
  if (query.page) params.set("page", String(query.page));
  if (query.limit) params.set("limit", String(query.limit));
  if (query.q?.trim()) params.set("q", query.q.trim());

  const qs = params.toString();
  return apiRequest<PaginatedResponse<Transaction>>(`/api/v1/transactions${qs ? `?${qs}` : ""}`);
}
