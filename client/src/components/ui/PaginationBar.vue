<script setup lang="ts">
import BaseButton from "@/components/ui/BaseButton.vue";
import type { PaginationMeta } from "@/types/api";

defineProps<{
  pagination: PaginationMeta;
  loading?: boolean;
}>();

const emit = defineEmits<{
  change: [page: number];
}>();
</script>

<template>
  <div
    v-if="pagination.total > 0"
    class="flex flex-col gap-3 rounded-lg border border-border bg-surface px-4 py-3 text-sm sm:flex-row sm:items-center sm:justify-between"
  >
    <p class="text-xs text-muted">
      Page <span class="font-medium text-text">{{ pagination.page }}</span> of
      <span class="font-medium text-text">{{ Math.max(pagination.total_pages, 1) }}</span>
      <span class="ml-1">({{ pagination.total }} total)</span>
    </p>

    <div class="flex items-center gap-2">
      <BaseButton
        variant="secondary"
        :disabled="loading || pagination.page <= 1"
        @click="emit('change', pagination.page - 1)"
      >
        Previous
      </BaseButton>
      <BaseButton
        variant="secondary"
        :disabled="loading || pagination.page >= pagination.total_pages"
        @click="emit('change', pagination.page + 1)"
      >
        Next
      </BaseButton>
    </div>
  </div>
</template>
