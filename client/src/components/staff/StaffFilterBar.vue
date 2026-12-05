<script setup lang="ts">
import { reactive, ref } from "vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import FormInput from "@/components/ui/FormInput.vue";
import FormSelect from "@/components/ui/FormSelect.vue";
import { staffFilterSchema, type StaffFilterParsed } from "@/schemas/staff";
import { mapZodErrors } from "@/utils/validation";

defineProps<{
  loading?: boolean;
}>();

const emit = defineEmits<{
  apply: [filters: StaffFilterParsed];
  reset: [];
}>();

const status = ref("");
const from = ref("");
const to = ref("");
const minAmount = ref<string | number>("");
const maxAmount = ref<string | number>("");

const errors = reactive({
  status: "",
  from: "",
  to: "",
  minAmount: "",
  maxAmount: "",
});

const statusOptions = [
  { value: "completed", label: "Completed" },
  { value: "flagged", label: "Flagged" },
  { value: "approved", label: "Approved" },
];

function handleApply(): void {
  const parsed = staffFilterSchema.safeParse({
    status: status.value,
    from: from.value,
    to: to.value,
    minAmount: minAmount.value,
    maxAmount: maxAmount.value,
  });

  if (!parsed.success) {
    mapZodErrors(parsed.error.issues, errors);
    return;
  }

  errors.status = "";
  errors.from = "";
  errors.to = "";
  errors.minAmount = "";
  errors.maxAmount = "";
  emit("apply", parsed.data);
}

function handleReset(): void {
  status.value = "";
  from.value = "";
  to.value = "";
  minAmount.value = "";
  maxAmount.value = "";
  errors.status = "";
  errors.from = "";
  errors.to = "";
  errors.minAmount = "";
  errors.maxAmount = "";
  emit("reset");
}
</script>

<template>
  <form
    class="space-y-4 rounded-lg border border-border bg-surface p-5 shadow-xs"
    novalidate
    @submit.prevent="handleApply"
  >
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
      <FormSelect
        id="filter-status"
        v-model="status"
        label="Status"
        placeholder="All statuses"
        allow-empty
        :options="statusOptions"
        :error="errors.status"
        :disabled="loading"
      />

      <FormInput
        id="filter-from"
        v-model="from"
        label="From date"
        type="date"
        :error="errors.from"
        :disabled="loading"
      />

      <FormInput
        id="filter-to"
        v-model="to"
        label="To date"
        type="date"
        :error="errors.to"
        :disabled="loading"
      />

      <FormInput
        id="filter-min"
        v-model="minAmount"
        label="Min amount"
        type="number"
        step="0.01"
        placeholder="0.00"
        :error="errors.minAmount"
        :disabled="loading"
      />

      <FormInput
        id="filter-max"
        v-model="maxAmount"
        label="Max amount"
        type="number"
        step="0.01"
        placeholder="10000.00"
        :error="errors.maxAmount"
        :disabled="loading"
      />
    </div>

    <div class="flex items-center justify-end gap-2">
      <BaseButton variant="secondary" :disabled="loading" @click="handleReset"> Reset </BaseButton>
      <BaseButton type="submit" :loading="loading"> Apply filters </BaseButton>
    </div>
  </form>
</template>
