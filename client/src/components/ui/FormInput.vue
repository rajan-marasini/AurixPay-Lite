<script setup lang="ts">
interface Props {
  id: string;
  label: string;
  type?: string;
  step?: string;
  placeholder?: string;
  autocomplete?: string;
  error?: string;
  disabled?: boolean;
}

withDefaults(defineProps<Props>(), {
  type: "text",
  step: undefined,
  placeholder: "",
  autocomplete: "off",
  error: "",
  disabled: false,
});

const model = defineModel<string | number>({ default: "" });
</script>

<template>
  <div class="space-y-1.5">
    <label :for="id" class="block text-sm font-medium text-text">
      {{ label }}
    </label>
    <input
      :id="id"
      v-model="model"
      :type="type"
      :step="step"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      :disabled="disabled"
      class="w-full rounded-md border bg-surface px-3 py-2 text-sm text-text placeholder:text-muted/70 focus:outline-none focus:ring-2 focus:ring-primary/20 disabled:cursor-not-allowed disabled:bg-surface-muted disabled:opacity-70"
      :class="error ? 'border-danger focus:border-danger' : 'border-border focus:border-primary'"
    />
    <p v-if="error" class="text-xs text-danger">{{ error }}</p>
  </div>
</template>
