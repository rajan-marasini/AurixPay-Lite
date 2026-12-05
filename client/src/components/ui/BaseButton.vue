<script setup lang="ts">
interface Props {
  type?: "button" | "submit" | "reset";
  variant?: "primary" | "secondary" | "danger";
  loading?: boolean;
  disabled?: boolean;
  block?: boolean;
}

withDefaults(defineProps<Props>(), {
  type: "button",
  variant: "primary",
  loading: false,
  disabled: false,
  block: false,
});
</script>

<template>
  <button
    :type="type"
    :disabled="disabled || loading"
    class="inline-flex items-center justify-center gap-2 rounded-md px-4 py-2 text-sm font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-primary/25 disabled:cursor-not-allowed disabled:opacity-60"
    :class="[
      block ? 'w-full' : '',
      variant === 'primary' && 'bg-primary text-primary-text hover:bg-primary-hover',
      variant === 'secondary' && 'border border-border bg-surface text-text hover:bg-surface-muted',
      variant === 'danger' && 'bg-danger text-primary-text hover:opacity-90',
    ]"
  >
    <span
      v-if="loading"
      class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"
      aria-hidden="true"
    />
    <slot />
  </button>
</template>
