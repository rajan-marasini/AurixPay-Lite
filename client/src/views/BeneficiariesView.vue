<script setup lang="ts">
import { onMounted, ref } from "vue";
import { deleteBeneficiary, fetchBeneficiaries } from "@/api/beneficiary";
import { ApiError } from "@/api/http";
import BeneficiaryForm from "@/components/beneficiary/BeneficiaryForm.vue";
import BeneficiaryList from "@/components/beneficiary/BeneficiaryList.vue";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import type { Beneficiary } from "@/types/api";

const beneficiaries = ref<Beneficiary[]>([]);
const loading = ref(true);
const deletingId = ref<string | null>(null);
const errorMessage = ref("");
const successMessage = ref("");

async function loadBeneficiaries(): Promise<void> {
  loading.value = true;
  errorMessage.value = "";

  try {
    beneficiaries.value = await fetchBeneficiaries();
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError ? err.message : "Unable to load beneficiaries right now.";
  } finally {
    loading.value = false;
  }
}

function handleCreated(created: Beneficiary): void {
  beneficiaries.value = [created, ...beneficiaries.value];
  errorMessage.value = "";
  successMessage.value = `${created.name} was added to your beneficiaries.`;
}

async function handleDelete(id: string): Promise<void> {
  errorMessage.value = "";
  successMessage.value = "";
  deletingId.value = id;

  try {
    await deleteBeneficiary(id);
    beneficiaries.value = beneficiaries.value.filter((item) => item.id !== id);
    successMessage.value = "Beneficiary removed.";
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError ? err.message : "Unable to delete beneficiary right now.";
  } finally {
    deletingId.value = null;
  }
}

onMounted(loadBeneficiaries);
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold text-text">Beneficiaries</h1>
      <p class="text-sm text-muted">Manage saved recipients for outbound transfers</p>
    </div>

    <AlertBanner variant="success" :message="successMessage" />
    <AlertBanner variant="error" :message="errorMessage" />

    <BeneficiaryForm @created="handleCreated" />

    <section class="space-y-3">
      <h2 class="text-base font-semibold text-text">Saved Recipients</h2>
      <BeneficiaryList
        :beneficiaries="beneficiaries"
        :loading="loading"
        :deleting-id="deletingId"
        @delete="handleDelete"
      />
    </section>
  </div>
</template>
