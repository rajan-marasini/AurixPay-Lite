<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError } from "@/api/http";
import { fetchAuditLogs } from "@/api/staff";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import PaginationBar from "@/components/ui/PaginationBar.vue";
import type { AuditLog, PaginationMeta } from "@/types/api";
import { formatDate, formatMoney } from "@/utils/format";

const PAGE_LIMIT = 20;

const logs = ref<AuditLog[]>([]);
const pagination = ref<PaginationMeta>({
  page: 1,
  limit: PAGE_LIMIT,
  total: 0,
  total_pages: 0,
});
const loading = ref(true);
const errorMessage = ref("");

async function loadLogs(page = 1): Promise<void> {
  loading.value = true;
  errorMessage.value = "";

  try {
    const res = await fetchAuditLogs(page, PAGE_LIMIT);
    logs.value = res.items ?? [];
    pagination.value = res.pagination;
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError
        ? err.message
        : "Unable to load audit logs. Ensure audit-service is running.";
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void loadLogs(1);
});
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-xl font-semibold text-text">Audit Logs</h1>
        <p class="text-sm text-muted">Asynchronous transfer events recorded by audit-service</p>
      </div>
      <BaseButton variant="secondary" :loading="loading" @click="loadLogs(pagination.page)">
        Refresh
      </BaseButton>
    </div>

    <AlertBanner variant="error" :message="errorMessage" />

    <div class="overflow-hidden rounded-lg border border-border bg-surface shadow-xs">
      <div v-if="loading" class="p-8 text-center text-sm text-muted">Loading audit logs...</div>

      <div v-else-if="logs.length === 0" class="p-8 text-center text-sm text-muted">
        No audit events recorded yet.
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[680px] border-collapse text-left text-sm">
          <thead>
            <tr
              class="border-b border-border bg-surface-muted text-xs font-medium uppercase tracking-wider text-muted"
            >
              <th class="px-4 py-3">Event</th>
              <th class="px-4 py-3">Reference</th>
              <th class="px-4 py-3">Summary</th>
              <th class="px-4 py-3 text-right">Amount</th>
              <th class="px-4 py-3">Recorded At</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="log in logs" :key="log.id" class="hover:bg-surface-muted/60">
              <td class="px-4 py-3 font-mono text-xs text-text">{{ log.event_type }}</td>
              <td class="px-4 py-3 font-mono text-xs text-muted">{{ log.reference_number }}</td>
              <td class="px-4 py-3 text-text">{{ log.summary }}</td>
              <td class="px-4 py-3 text-right font-mono font-medium text-text whitespace-nowrap">
                {{ formatMoney(log.amount, log.currency) }}
              </td>
              <td class="px-4 py-3 text-xs text-muted whitespace-nowrap">
                {{ formatDate(log.created_at) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <PaginationBar :pagination="pagination" :loading="loading" @change="(page) => loadLogs(page)" />
  </div>
</template>
