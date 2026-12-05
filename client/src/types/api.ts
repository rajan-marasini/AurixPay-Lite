export type UserRole = "customer" | "staff";

export type TransactionStatus = "completed" | "flagged" | "approved";

export interface User {
  id: string;
  full_name: string;
  email: string;
  role: UserRole;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface LoginPayload {
  user: User;
  token: string;
}

export interface AccountSummary {
  id: string;
  account_number: string;
  balance: number;
  currency: string;
}

export interface Transaction {
  id: string;
  reference_number: string;
  sender_account_id?: string;
  beneficiary_id?: string;
  beneficiary_name: string;
  beneficiary_account_number: string;
  amount: number;
  currency: string;
  description?: string;
  status: TransactionStatus;
  reviewed_by?: string;
  reviewed_at?: string;
  created_at: string;
  updated_at?: string;
}

export interface DashboardData {
  account: AccountSummary;
  recent_transactions: Transaction[];
}

export interface Beneficiary {
  id: string;
  name: string;
  account_number: string;
  bank_name: string;
  created_at: string;
  updated_at: string;
}

export interface PaginationMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export interface PaginatedResponse<T> {
  items: T[];
  pagination: PaginationMeta;
}

export interface Notification {
  id: string;
  user_id: string;
  transaction_id: string;
  title: string;
  message: string;
  is_read: boolean;
  created_at: string;
}

export interface AuditLog {
  id: string;
  event_type: string;
  transaction_id: string;
  reference_number: string;
  actor_user_id: string;
  amount: number;
  currency: string;
  summary: string;
  created_at: string;
}
