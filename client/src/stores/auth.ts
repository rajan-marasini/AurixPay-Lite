import { computed, ref } from "vue";
import { defineStore } from "pinia";
import { fetchMeRequest, loginRequest, logoutRequest, registerRequest } from "@/api/auth";
import { clearAuthToken, getAuthToken, setAuthToken } from "@/api/http";
import type { User } from "@/types/api";

export const useAuthStore = defineStore("auth", () => {
  const user = ref<User | null>(null);
  const initialized = ref(false);

  const isAuthenticated = computed(() => user.value !== null);
  const isStaff = computed(() => user.value?.role === "staff");
  const isCustomer = computed(() => user.value?.role === "customer");

  async function init(): Promise<void> {
    if (initialized.value) return;
    initialized.value = true;

    if (!getAuthToken()) return;

    try {
      user.value = await fetchMeRequest();
    } catch {
      clearAuthToken();
      user.value = null;
    }
  }

  async function login(email: string, password: string): Promise<User> {
    const res = await loginRequest(email, password);
    setAuthToken(res.token);
    user.value = res.user;
    initialized.value = true;
    return res.user;
  }

  async function register(fullName: string, email: string, password: string): Promise<User> {
    return registerRequest(fullName, email, password);
  }

  async function logout(): Promise<void> {
    try {
      if (getAuthToken()) {
        await logoutRequest();
      }
    } finally {
      clearAuthToken();
      user.value = null;
    }
  }

  function defaultRoute(): string {
    if (isStaff.value) return "/staff/transactions";
    return "/dashboard";
  }

  return {
    user,
    initialized,
    isAuthenticated,
    isStaff,
    isCustomer,
    init,
    login,
    register,
    logout,
    defaultRoute,
  };
});
