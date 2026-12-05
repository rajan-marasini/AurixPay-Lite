<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { fetchDashboard, fetchNotifications, markNotificationRead } from '@/api/account'
import { ApiError } from '@/api/http'
import BalanceCard from '@/components/account/BalanceCard.vue'
import TransactionTable from '@/components/transaction/TransactionTable.vue'
import AlertBanner from '@/components/ui/AlertBanner.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import type { DashboardData, Notification } from '@/types/api'
import { formatDate } from '@/utils/format'

const dashboard = ref<DashboardData | null>(null)
const notifications = ref<Notification[]>([])
const loading = ref(true)
const errorMessage = ref('')

async function loadDashboard(): Promise<void> {
  loading.value = true
  errorMessage.value = ''

  try {
    dashboard.value = await fetchDashboard()
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError ? err.message : 'Unable to load dashboard right now.'
  } finally {
    loading.value = false
  }

  try {
    const notifData = await fetchNotifications(1, 5)
    notifications.value = notifData.items ?? []
  } catch {
    // Non-critical: audit-service notifications do not block core dashboard display.
  }
}

async function handleMarkRead(id: string): Promise<void> {
  try {
    await markNotificationRead(id)
    const target = notifications.value.find((n) => n.id === id)
    if (target) target.is_read = true
  } catch {
    // Ignore transient read-mark error
  }
}

onMounted(loadDashboard)
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-xl font-semibold text-text">Overview</h1>
        <p class="text-sm text-muted">Your account balance and latest transfers</p>
      </div>
      <BaseButton variant="secondary" :loading="loading" @click="loadDashboard">
        Refresh
      </BaseButton>
    </div>

    <AlertBanner variant="error" :message="errorMessage" />

    <div v-if="loading && !dashboard" class="rounded-lg border border-border bg-surface p-8 text-center text-sm text-muted">
      Loading account overview...
    </div>

    <template v-else-if="dashboard">
      <BalanceCard :account="dashboard.account" />

      <section class="space-y-3">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-semibold text-text">Last 5 Transactions</h2>
          <RouterLink to="/transactions" class="text-sm font-medium text-primary hover:underline">
            View all
          </RouterLink>
        </div>

        <TransactionTable
          :transactions="dashboard.recent_transactions"
          empty-message="You haven't made any transfers yet."
        />
      </section>

      <section v-if="notifications.length > 0" class="space-y-3">
        <h2 class="text-base font-semibold text-text">Recent Notifications</h2>
        <div class="divide-y divide-border rounded-lg border border-border bg-surface shadow-xs">
          <div
            v-for="item in notifications"
            :key="item.id"
            class="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
          >
            <div>
              <p class="text-sm font-medium text-text">
                {{ item.title }}
                <span
                  v-if="!item.is_read"
                  class="ml-1.5 inline-block rounded bg-primary px-1.5 py-0.5 text-[11px] font-medium text-primary-text"
                >
                  New
                </span>
              </p>
              <p class="text-xs text-muted">{{ item.message }}</p>
              <p class="mt-0.5 text-[11px] text-muted">{{ formatDate(item.created_at) }}</p>
            </div>
            <BaseButton
              v-if="!item.is_read"
              variant="secondary"
              @click="handleMarkRead(item.id)"
            >
              Mark read
            </BaseButton>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
