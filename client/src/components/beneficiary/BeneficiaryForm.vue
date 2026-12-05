<script setup lang="ts">
import { reactive, ref } from "vue";
import { createBeneficiary } from "@/api/beneficiary";
import { ApiError } from "@/api/http";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import FormInput from "@/components/ui/FormInput.vue";
import { beneficiarySchema } from "@/schemas/beneficiary";
import type { Beneficiary } from "@/types/api";
import { mapZodErrors } from "@/utils/validation";

const emit = defineEmits<{
  created: [beneficiary: Beneficiary];
}>();

const name = ref("");
const accountNumber = ref("");
const bankName = ref("");
const loading = ref(false);
const serverError = ref("");

const errors = reactive({
  name: "",
  accountNumber: "",
  bankName: "",
});

async function handleSubmit(): Promise<void> {
  serverError.value = "";
  errors.name = "";
  errors.accountNumber = "";
  errors.bankName = "";

  const parsed = beneficiarySchema.safeParse({
    name: name.value,
    accountNumber: accountNumber.value,
    bankName: bankName.value,
  });

  if (!parsed.success) {
    mapZodErrors(parsed.error.issues, errors);
    return;
  }

  loading.value = true;
  try {
    const created = await createBeneficiary({
      name: parsed.data.name,
      account_number: parsed.data.accountNumber.toUpperCase(),
      bank_name: parsed.data.bankName,
    });
    name.value = "";
    accountNumber.value = "";
    bankName.value = "";
    emit("created", created);
  } catch (err) {
    serverError.value =
      err instanceof ApiError ? err.message : "Failed to add beneficiary. Please try again.";
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <section class="rounded-lg border border-border bg-surface p-6 shadow-xs">
    <h2 class="text-base font-semibold text-text">Add Beneficiary</h2>
    <p class="mt-0.5 text-xs text-muted">Save a recipient to transfer money quickly</p>

    <form class="mt-4 space-y-4" novalidate @submit.prevent="handleSubmit">
      <AlertBanner variant="error" :message="serverError" />

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <FormInput
          id="ben-name"
          v-model="name"
          label="Recipient name"
          placeholder="Bob Martinez"
          :error="errors.name"
          :disabled="loading"
        />

        <FormInput
          id="ben-account"
          v-model="accountNumber"
          label="Account number"
          placeholder="AXP100000002"
          :error="errors.accountNumber"
          :disabled="loading"
        />

        <FormInput
          id="ben-bank"
          v-model="bankName"
          label="Bank name"
          placeholder="Aurix Bank"
          :error="errors.bankName"
          :disabled="loading"
        />
      </div>

      <div class="flex justify-end">
        <BaseButton type="submit" :loading="loading">
          {{ loading ? "Saving..." : "Add beneficiary" }}
        </BaseButton>
      </div>
    </form>
  </section>
</template>
