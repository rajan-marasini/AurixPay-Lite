<script setup lang="ts">
import { RouterLink } from "vue-router";
import type { AccountSummary } from "@/types/api";
import { formatMoney } from "@/utils/format";

defineProps<{
  account: AccountSummary;
}>();
</script>

<template>
  <section class="rounded-lg border border-border bg-surface p-6 shadow-xs">
    <div class="flex flex-col gap-5 sm:flex-row sm:items-center sm:justify-between">
      <div class="space-y-1">
        <p class="text-xs font-medium uppercase tracking-wider text-muted">Available Balance</p>
        <p class="text-3xl font-semibold tracking-tight text-text">
          {{ formatMoney(account.balance, account.currency) }}
        </p>
        <p class="font-mono text-xs text-muted">Account No: {{ account.account_number }}</p>
      </div>

      <div class="flex flex-wrap gap-2.5">
        <RouterLink
          to="/transfer"
          class="inline-flex items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-text transition-colors hover:bg-primary-hover"
        >
          Send money
        </RouterLink>
        <RouterLink
          to="/beneficiaries"
          class="inline-flex items-center justify-center rounded-md border border-border bg-surface px-4 py-2 text-sm font-medium text-text transition-colors hover:bg-surface-muted"
        >
          Manage beneficiaries
        </RouterLink>
      </div>
    </div>
  </section>
</template>
