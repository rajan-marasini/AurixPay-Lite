<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import BaseButton from "@/components/ui/BaseButton.vue";
import { useAuthStore } from "@/stores/auth";

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();
const mobileOpen = ref(false);

const navItems = computed(() => {
  if (auth.isStaff) {
    return [
      { label: "Transactions", to: "/staff/transactions" },
      { label: "Audit Logs", to: "/staff/audit-logs" },
    ];
  }
  return [
    { label: "Dashboard", to: "/dashboard" },
    { label: "Send Money", to: "/transfer" },
    { label: "Beneficiaries", to: "/beneficiaries" },
    { label: "Transactions", to: "/transactions" },
  ];
});

function isActive(path: string): boolean {
  return route.path === path;
}

async function handleLogout(): Promise<void> {
  mobileOpen.value = false;
  await auth.logout();
  await router.push("/login");
}
</script>

<template>
  <div class="min-h-screen bg-bg">
    <header class="border-b border-border bg-surface">
      <div class="mx-auto flex h-15 max-w-6xl items-center justify-between px-4 sm:px-6">
        <div class="flex items-center gap-6">
          <RouterLink :to="auth.defaultRoute()" class="flex items-center gap-2">
            <span
              class="rounded bg-primary px-2 py-0.5 text-xs font-semibold tracking-wide text-primary-text"
            >
              AURIXPAY
            </span>
            <span class="text-sm font-semibold text-text">Lite</span>
          </RouterLink>

          <nav class="hidden items-center gap-1 md:flex" aria-label="Main navigation">
            <RouterLink
              v-for="item in navItems"
              :key="item.to"
              :to="item.to"
              class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
              :class="
                isActive(item.to)
                  ? 'bg-surface-muted text-primary'
                  : 'text-muted hover:bg-surface-muted hover:text-text'
              "
            >
              {{ item.label }}
            </RouterLink>
          </nav>
        </div>

        <div class="hidden items-center gap-4 md:flex">
          <div class="text-right">
            <p class="text-sm font-medium text-text">{{ auth.user?.full_name }}</p>
            <p class="text-xs capitalize text-muted">{{ auth.user?.role }}</p>
          </div>
          <BaseButton variant="secondary" @click="handleLogout">Sign out</BaseButton>
        </div>

        <button
          type="button"
          class="rounded-md border border-border p-2 text-sm text-text md:hidden"
          aria-label="Toggle navigation"
          @click="mobileOpen = !mobileOpen"
        >
          {{ mobileOpen ? "Close" : "Menu" }}
        </button>
      </div>

      <div
        v-if="mobileOpen"
        class="border-t border-border bg-surface px-4 py-3 space-y-2 md:hidden"
      >
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="block rounded-md px-3 py-2 text-sm font-medium"
          :class="
            isActive(item.to) ? 'bg-surface-muted text-primary' : 'text-muted hover:text-text'
          "
          @click="mobileOpen = false"
        >
          {{ item.label }}
        </RouterLink>

        <div class="flex items-center justify-between border-t border-border pt-3">
          <div>
            <p class="text-sm font-medium text-text">{{ auth.user?.full_name }}</p>
            <p class="text-xs capitalize text-muted">{{ auth.user?.role }}</p>
          </div>
          <BaseButton variant="secondary" @click="handleLogout">Sign out</BaseButton>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-6xl px-4 py-6 sm:px-6 sm:py-8">
      <RouterView />
    </main>
  </div>
</template>
