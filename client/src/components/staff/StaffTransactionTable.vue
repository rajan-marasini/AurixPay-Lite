<script setup lang="ts">
import BaseButton from "@/components/ui/BaseButton.vue";
import StatusBadge from "@/components/ui/StatusBadge.vue";
import type { Transaction } from "@/types/api";
import { formatDate, formatMoney } from "@/utils/format";

defineProps<{
  transactions: Transaction[];
  loading?: boolean;
  actingId?: string | null;
}>();

const emit = defineEmits<{
  flag: [id: string];
  approve: [id: string];
}>();
</script>

<template>
  <div class="overflow-hidden rounded-lg border border-border bg-surface shadow-xs">
    <div v-if="loading" class="p-8 text-center text-sm text-muted">Loading transactions...</div>

    <div v-else-if="transactions.length === 0" class="p-8 text-center text-sm text-muted">
      No transactions matched the selected filters.
    </div>

    <div v-else class="overflow-x-auto">
      <table class="w-full min-w-[780px] border-collapse text-left text-sm">
        <thead>
          <tr
            class="border-b border-border bg-surface-muted text-xs font-medium uppercase tracking-wider text-muted"
          >
            <th class="px-4 py-3">Reference</th>
            <th class="px-4 py-3">Beneficiary</th>
            <th class="px-4 py-3">Created</th>
            <th class="px-4 py-3 text-right">Amount</th>
            <th class="px-4 py-3">Status</th>
            <th class="px-4 py-3 text-right">Review Action</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-for="tx in transactions" :key="tx.id" class="hover:bg-surface-muted/60">
            <td class="px-4 py-3">
              <p class="font-mono text-xs font-medium text-text">{{ tx.reference_number }}</p>
              <p v-if="tx.description" class="mt-0.5 text-xs text-muted">{{ tx.description }}</p>
            </td>
            <td class="px-4 py-3">
              <p class="font-medium text-text">{{ tx.beneficiary_name }}</p>
              <p class="font-mono text-xs text-muted">{{ tx.beneficiary_account_number }}</p>
            </td>
            <td class="px-4 py-3 text-xs text-muted whitespace-nowrap">
              <p>{{ formatDate(tx.created_at) }}</p>
              <p v-if="tx.reviewed_at" class="mt-0.5 text-[11px]">
                Reviewed {{ formatDate(tx.reviewed_at) }}
              </p>
            </td>
            <td class="px-4 py-3 text-right font-mono font-medium text-text whitespace-nowrap">
              {{ formatMoney(tx.amount, tx.currency) }}
            </td>
            <td class="px-4 py-3">
              <StatusBadge :status="tx.status" />
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center justify-end gap-2">
                <BaseButton
                  variant="secondary"
                  :disabled="Boolean(actingId) || tx.status === 'approved'"
                  :loading="actingId === `${tx.id}:approve`"
                  @click="emit('approve', tx.id)"
                >
                  Approve
                </BaseButton>
                <BaseButton
                  variant="danger"
                  :disabled="Boolean(actingId) || tx.status === 'flagged'"
                  :loading="actingId === `${tx.id}:flag`"
                  @click="emit('flag', tx.id)"
                >
                  Flag
                </BaseButton>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
