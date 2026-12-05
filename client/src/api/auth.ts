import { apiRequest } from "./http";
import type { LoginPayload, User } from "@/types/api";

export function loginRequest(email: string, password: string): Promise<LoginPayload> {
  return apiRequest<LoginPayload>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export function registerRequest(fullName: string, email: string, password: string): Promise<User> {
  return apiRequest<User>("/api/v1/auth/register", {
    method: "POST",
    body: JSON.stringify({ full_name: fullName, email, password }),
  });
}

export function fetchMeRequest(): Promise<User> {
  return apiRequest<User>("/api/v1/auth/me");
}

export function logoutRequest(): Promise<void> {
  return apiRequest<void>("/api/v1/auth/logout", { method: "POST" });
}
