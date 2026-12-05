<script setup lang="ts">
interface Props {
  variant?: "error" | "success";
  message: string;
}

withDefaults(defineProps<Props>(), {
  variant: "error",
});
</script>

<template>
  <div
    v-if="message"
    role="alert"
    class="rounded-md border px-3 py-2.5 text-sm"
    :class="
      variant === 'success'
        ? 'border-success-border bg-success-bg text-success'
        : 'border-danger-border bg-danger-bg text-danger'
    "
  >
    {{ message }}
  </div>
</template>
