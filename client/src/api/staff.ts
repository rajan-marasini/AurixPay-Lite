import { apiRequest } from "./http";
import type { AuditLog, PaginatedResponse, Transaction, TransactionStatus } from "@/types/api";

export interface StaffTransactionsQuery {
  page?: number;
  limit?: number;
  status?: TransactionStatus | "";
  from?: string;
  to?: string;
  min_amount?: number;
  max_amount?: number;
}

export function fetchStaffTransactions(
  query: StaffTransactionsQuery = {}
): Promise<PaginatedResponse<Transaction>> {
  const params = new URLSearchParams();
  if (query.page) params.set("page", String(query.page));
  if (query.limit) params.set("limit", String(query.limit));
  if (query.status) params.set("status", query.status);
  if (query.from) params.set("from", query.from);
  if (query.to) params.set("to", query.to);
  if (query.min_amount !== undefined) params.set("min_amount", String(query.min_amount));
  if (query.max_amount !== undefined) params.set("max_amount", String(query.max_amount));

  const qs = params.toString();
  return apiRequest<PaginatedResponse<Transaction>>(
    `/api/v1/staff/transactions${qs ? `?${qs}` : ""}`
  );
}

export function flagTransaction(id: string): Promise<Transaction> {
  return apiRequest<Transaction>(`/api/v1/staff/transactions/${id}/flag`, {
    method: "PATCH",
  });
}

export function approveTransaction(id: string): Promise<Transaction> {
  return apiRequest<Transaction>(`/api/v1/staff/transactions/${id}/approve`, {
    method: "PATCH",
  });
}

export function fetchAuditLogs(page = 1, limit = 20): Promise<PaginatedResponse<AuditLog>> {
  return apiRequest<PaginatedResponse<AuditLog>>(`/api/v1/audit-logs?page=${page}&limit=${limit}`);
}
