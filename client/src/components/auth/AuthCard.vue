<script setup lang="ts">
defineProps<{
  title: string;
  subtitle: string;
}>();
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-bg px-4 py-10">
    <div class="w-full max-w-md space-y-6">
      <div class="text-center">
        <span
          class="inline-block rounded-md bg-primary px-2.5 py-1 text-xs font-semibold tracking-wide text-primary-text"
        >
          AURIXPAY LITE
        </span>
        <h1 class="mt-3 text-2xl font-semibold text-text">{{ title }}</h1>
        <p class="mt-1 text-sm text-muted">{{ subtitle }}</p>
      </div>

      <div class="rounded-lg border border-border bg-surface p-6 shadow-xs">
        <slot />
      </div>

      <div v-if="$slots.footer" class="text-center text-sm text-muted">
        <slot name="footer" />
      </div>
    </div>
  </div>
</template>
