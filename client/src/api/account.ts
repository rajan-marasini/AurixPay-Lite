import { apiRequest } from "./http";
import type { DashboardData, Notification, PaginatedResponse } from "@/types/api";

export function fetchDashboard(): Promise<DashboardData> {
  return apiRequest<DashboardData>("/api/v1/dashboard");
}

export function fetchNotifications(page = 1, limit = 5): Promise<PaginatedResponse<Notification>> {
  return apiRequest<PaginatedResponse<Notification>>(
    `/api/v1/notifications?page=${page}&limit=${limit}`
  );
}

export function markNotificationRead(id: string): Promise<void> {
  return apiRequest<void>(`/api/v1/notifications/${id}/read`, { method: "PATCH" });
}
