<script setup lang="ts">
import { RouterLink } from "vue-router";
import BaseButton from "@/components/ui/BaseButton.vue";
import type { Beneficiary } from "@/types/api";
import { formatDate } from "@/utils/format";

defineProps<{
  beneficiaries: Beneficiary[];
  loading?: boolean;
  deletingId?: string | null;
}>();

const emit = defineEmits<{
  delete: [id: string];
}>();
</script>

<template>
  <div class="overflow-hidden rounded-lg border border-border bg-surface shadow-xs">
    <div v-if="loading" class="p-8 text-center text-sm text-muted">Loading beneficiaries...</div>

    <div v-else-if="beneficiaries.length === 0" class="p-8 text-center text-sm text-muted">
      No saved beneficiaries yet. Add one above to get started.
    </div>

    <div v-else class="overflow-x-auto">
      <table class="w-full min-w-[560px] border-collapse text-left text-sm">
        <thead>
          <tr
            class="border-b border-border bg-surface-muted text-xs font-medium uppercase tracking-wider text-muted"
          >
            <th class="px-4 py-3">Name</th>
            <th class="px-4 py-3">Account Number</th>
            <th class="px-4 py-3">Bank</th>
            <th class="px-4 py-3">Added</th>
            <th class="px-4 py-3 text-right">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr v-for="item in beneficiaries" :key="item.id" class="hover:bg-surface-muted/60">
            <td class="px-4 py-3 font-medium text-text">{{ item.name }}</td>
            <td class="px-4 py-3 font-mono text-xs text-text">{{ item.account_number }}</td>
            <td class="px-4 py-3 text-muted">{{ item.bank_name }}</td>
            <td class="px-4 py-3 text-xs text-muted whitespace-nowrap">
              {{ formatDate(item.created_at) }}
            </td>
            <td class="px-4 py-3">
              <div class="flex items-center justify-end gap-2">
                <RouterLink
                  :to="{ path: '/transfer', query: { beneficiary: item.id } }"
                  class="rounded-md border border-border bg-surface px-3 py-1.5 text-xs font-medium text-text hover:bg-surface-muted"
                >
                  Send money
                </RouterLink>
                <BaseButton
                  variant="danger"
                  :loading="deletingId === item.id"
                  :disabled="Boolean(deletingId)"
                  @click="emit('delete', item.id)"
                >
                  Delete
                </BaseButton>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
