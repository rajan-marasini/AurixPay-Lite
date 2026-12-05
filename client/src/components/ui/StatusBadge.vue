<script setup lang="ts">
import type { TransactionStatus } from "@/types/api";

defineProps<{
  status: TransactionStatus;
}>();
</script>

<template>
  <span
    class="inline-flex items-center rounded-md border px-2 py-0.5 text-xs font-medium capitalize"
    :class="[
      status === 'completed' && 'border-border bg-surface-muted text-text',
      status === 'approved' && 'border-success-border bg-success-bg text-success',
      status === 'flagged' && 'border-warning-border bg-warning-bg text-warning',
    ]"
  >
    {{ status }}
  </span>
</template>
