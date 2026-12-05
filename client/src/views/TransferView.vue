<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { fetchDashboard } from "@/api/account";
import { fetchBeneficiaries } from "@/api/beneficiary";
import { ApiError } from "@/api/http";
import { createTransfer } from "@/api/transaction";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import FormInput from "@/components/ui/FormInput.vue";
import FormSelect from "@/components/ui/FormSelect.vue";
import { createTransferSchema } from "@/schemas/transfer";
import type { AccountSummary, Beneficiary, Transaction } from "@/types/api";
import { formatMoney } from "@/utils/format";
import { mapZodErrors } from "@/utils/validation";

const route = useRoute();

const account = ref<AccountSummary | null>(null);
const beneficiaries = ref<Beneficiary[]>([]);
const loadingData = ref(true);
const submitting = ref(false);
const serverError = ref("");
const completedTransfer = ref<Transaction | null>(null);

const beneficiaryId = ref("");
const amount = ref<string | number>("");
const description = ref("");

const errors = reactive({
  beneficiaryId: "",
  amount: "",
  description: "",
});

const beneficiaryOptions = computed(() =>
  beneficiaries.value.map((b) => ({
    value: b.id,
    label: `${b.name} — ${b.account_number} (${b.bank_name})`,
  }))
);

async function loadInitialData(): Promise<void> {
  loadingData.value = true;
  serverError.value = "";

  try {
    const [dashboardData, beneficiaryData] = await Promise.all([
      fetchDashboard(),
      fetchBeneficiaries(),
    ]);
    account.value = dashboardData.account;
    beneficiaries.value = beneficiaryData;

    const preselected = route.query.beneficiary;
    if (typeof preselected === "string" && beneficiaryData.some((b) => b.id === preselected)) {
      beneficiaryId.value = preselected;
    }
  } catch (err) {
    serverError.value =
      err instanceof ApiError ? err.message : "Unable to load transfer details right now.";
  } finally {
    loadingData.value = false;
  }
}

async function handleSubmit(): Promise<void> {
  serverError.value = "";
  completedTransfer.value = null;
  errors.beneficiaryId = "";
  errors.amount = "";
  errors.description = "";

  const schema = createTransferSchema(account.value?.balance);
  const parsed = schema.safeParse({
    beneficiaryId: beneficiaryId.value,
    amount: amount.value,
    description: description.value,
  });

  if (!parsed.success) {
    mapZodErrors(parsed.error.issues, errors);
    return;
  }

  submitting.value = true;
  try {
    const tx = await createTransfer({
      beneficiary_id: parsed.data.beneficiaryId,
      amount: parsed.data.amount,
      description: parsed.data.description || undefined,
    });

    completedTransfer.value = tx;
    if (account.value) {
      account.value.balance = Math.round((account.value.balance - tx.amount) * 100) / 100;
    }
    amount.value = "";
    description.value = "";
  } catch (err) {
    serverError.value =
      err instanceof ApiError ? err.message : "Transfer could not be completed. Please try again.";
  } finally {
    submitting.value = false;
  }
}

onMounted(loadInitialData);
</script>

<template>
  <div class="mx-auto max-w-2xl space-y-6">
    <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h1 class="text-xl font-semibold text-text">Send Money</h1>
        <p class="text-sm text-muted">Transfer funds instantly to a saved beneficiary</p>
      </div>

      <div v-if="account" class="rounded-md border border-border bg-surface px-3.5 py-2 text-right">
        <p class="text-[11px] uppercase tracking-wider text-muted">Available Balance</p>
        <p class="font-mono text-sm font-semibold text-text">
          {{ formatMoney(account.balance, account.currency) }}
        </p>
      </div>
    </div>

    <AlertBanner variant="error" :message="serverError" />

    <div
      v-if="completedTransfer"
      role="status"
      class="rounded-lg border border-success-border bg-success-bg p-4 text-sm text-success space-y-1"
    >
      <p class="font-semibold">
        Sent {{ formatMoney(completedTransfer.amount, completedTransfer.currency) }} to
        {{ completedTransfer.beneficiary_name }}
      </p>
      <p class="font-mono text-xs">Reference: {{ completedTransfer.reference_number }}</p>
    </div>

    <div
      v-if="loadingData"
      class="rounded-lg border border-border bg-surface p-8 text-center text-sm text-muted"
    >
      Loading transfer form...
    </div>

    <div
      v-else-if="beneficiaries.length === 0"
      class="rounded-lg border border-border bg-surface p-6 text-center space-y-3"
    >
      <p class="text-sm text-muted">
        You need at least one saved beneficiary before sending money.
      </p>
      <RouterLink
        to="/beneficiaries"
        class="inline-flex items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-text hover:bg-primary-hover"
      >
        Add a beneficiary
      </RouterLink>
    </div>

    <form
      v-else
      class="space-y-4 rounded-lg border border-border bg-surface p-6 shadow-xs"
      novalidate
      @submit.prevent="handleSubmit"
    >
      <FormSelect
        id="transfer-beneficiary"
        v-model="beneficiaryId"
        label="Recipient"
        placeholder="Choose a saved beneficiary"
        :options="beneficiaryOptions"
        :error="errors.beneficiaryId"
        :disabled="submitting"
      />

      <FormInput
        id="transfer-amount"
        v-model="amount"
        label="Amount (USD)"
        type="number"
        step="0.01"
        placeholder="0.00"
        :error="errors.amount"
        :disabled="submitting"
      />

      <FormInput
        id="transfer-description"
        v-model="description"
        label="Description (optional)"
        placeholder="Monthly rent, invoice #104, etc."
        :error="errors.description"
        :disabled="submitting"
      />

      <div class="flex items-center justify-end gap-3 pt-2">
        <RouterLink
          to="/dashboard"
          class="rounded-md border border-border bg-surface px-4 py-2 text-sm font-medium text-text hover:bg-surface-muted"
        >
          Cancel
        </RouterLink>
        <BaseButton type="submit" :loading="submitting">
          {{ submitting ? "Sending..." : "Send money" }}
        </BaseButton>
      </div>
    </form>
  </div>
</template>
