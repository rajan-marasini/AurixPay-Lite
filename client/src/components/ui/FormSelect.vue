<script setup lang="ts">
export interface SelectOption {
  value: string;
  label: string;
}

interface Props {
  id: string;
  label: string;
  options: SelectOption[];
  placeholder?: string;
  allowEmpty?: boolean;
  error?: string;
  disabled?: boolean;
}

withDefaults(defineProps<Props>(), {
  placeholder: "Select an option",
  allowEmpty: false,
  error: "",
  disabled: false,
});

const model = defineModel<string>({ default: "" });
</script>

<template>
  <div class="space-y-1.5">
    <label :for="id" class="block text-sm font-medium text-text">
      {{ label }}
    </label>
    <select
      :id="id"
      v-model="model"
      :disabled="disabled"
      class="w-full rounded-md border bg-surface px-3 py-2 text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary/20 disabled:cursor-not-allowed disabled:bg-surface-muted disabled:opacity-70"
      :class="error ? 'border-danger focus:border-danger' : 'border-border focus:border-primary'"
    >
      <option value="" :disabled="!allowEmpty">{{ placeholder }}</option>
      <option v-for="option in options" :key="option.value" :value="option.value">
        {{ option.label }}
      </option>
    </select>
    <p v-if="error" class="text-xs text-danger">{{ error }}</p>
  </div>
</template>
