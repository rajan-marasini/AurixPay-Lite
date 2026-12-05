import { createRouter, createWebHistory } from "vue-router";
import AppLayout from "@/components/layout/AppLayout.vue";
import { useAuthStore } from "@/stores/auth";
import type { UserRole } from "@/types/api";
import BeneficiariesView from "@/views/BeneficiariesView.vue";
import DashboardView from "@/views/DashboardView.vue";
import LoginView from "@/views/LoginView.vue";
import RegisterView from "@/views/RegisterView.vue";
import StaffAuditLogsView from "@/views/StaffAuditLogsView.vue";
import StaffTransactionsView from "@/views/StaffTransactionsView.vue";
import TransactionsView from "@/views/TransactionsView.vue";
import TransferView from "@/views/TransferView.vue";

declare module "vue-router" {
  interface RouteMeta {
    guestOnly?: boolean;
    requiresAuth?: boolean;
    role?: UserRole;
  }
}

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/login",
      name: "login",
      component: LoginView,
      meta: { guestOnly: true },
    },
    {
      path: "/register",
      name: "register",
      component: RegisterView,
      meta: { guestOnly: true },
    },
    {
      path: "/",
      component: AppLayout,
      meta: { requiresAuth: true },
      children: [
        {
          path: "",
          redirect: "/dashboard",
        },
        {
          path: "dashboard",
          name: "dashboard",
          component: DashboardView,
          meta: { requiresAuth: true, role: "customer" },
        },
        {
          path: "beneficiaries",
          name: "beneficiaries",
          component: BeneficiariesView,
          meta: { requiresAuth: true, role: "customer" },
        },
        {
          path: "transfer",
          name: "transfer",
          component: TransferView,
          meta: { requiresAuth: true, role: "customer" },
        },
        {
          path: "transactions",
          name: "transactions",
          component: TransactionsView,
          meta: { requiresAuth: true, role: "customer" },
        },
        {
          path: "staff/transactions",
          name: "staff-transactions",
          component: StaffTransactionsView,
          meta: { requiresAuth: true, role: "staff" },
        },
        {
          path: "staff/audit-logs",
          name: "staff-audit-logs",
          component: StaffAuditLogsView,
          meta: { requiresAuth: true, role: "staff" },
        },
      ],
    },
  ],
});

router.beforeEach(async (to) => {
  const auth = useAuthStore();
  await auth.init();

  if (to.meta.guestOnly && auth.isAuthenticated) {
    return auth.defaultRoute();
  }

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return "/login";
  }

  if (to.meta.role && auth.user?.role !== to.meta.role) {
    return auth.defaultRoute();
  }

  return true;
});

export default router;
