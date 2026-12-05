<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { ApiError } from "@/api/http";
import { fetchCustomerTransactions } from "@/api/transaction";
import TransactionTable from "@/components/transaction/TransactionTable.vue";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import PaginationBar from "@/components/ui/PaginationBar.vue";
import type { PaginationMeta, Transaction } from "@/types/api";

const PAGE_LIMIT = 10;

const transactions = ref<Transaction[]>([]);
const pagination = ref<PaginationMeta>({
  page: 1,
  limit: PAGE_LIMIT,
  total: 0,
  total_pages: 0,
});
const searchQuery = ref("");
const loading = ref(true);
const errorMessage = ref("");

let debounceTimer: ReturnType<typeof setTimeout> | null = null;

async function loadTransactions(page = 1): Promise<void> {
  loading.value = true;
  errorMessage.value = "";

  try {
    const res = await fetchCustomerTransactions({
      page,
      limit: PAGE_LIMIT,
      q: searchQuery.value,
    });
    transactions.value = res.items ?? [];
    pagination.value = res.pagination;
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError ? err.message : "Unable to load transaction history right now.";
  } finally {
    loading.value = false;
  }
}

watch(searchQuery, () => {
  if (debounceTimer) clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => {
    void loadTransactions(1);
  }, 300);
});

function clearSearch(): void {
  if (debounceTimer) clearTimeout(debounceTimer);
  searchQuery.value = "";
  void loadTransactions(1);
}

function handlePageChange(nextPage: number): void {
  void loadTransactions(nextPage);
}

onMounted(() => {
  void loadTransactions(1);
});

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer);
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold text-text">Transaction History</h1>
      <p class="text-sm text-muted">
        Search transfers by beneficiary name, reference number, or amount
      </p>
    </div>

    <div
      class="flex flex-col gap-2 rounded-lg border border-border bg-surface p-4 shadow-xs sm:flex-row sm:items-center"
    >
      <div class="flex-1">
        <label for="tx-search" class="sr-only">Search transactions</label>
        <input
          id="tx-search"
          v-model="searchQuery"
          type="search"
          placeholder="Search beneficiary, reference (AXP-...), or amount..."
          class="w-full rounded-md border border-border bg-surface px-3 py-2 text-sm text-text placeholder:text-muted/70 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
        />
      </div>
      <div class="flex items-center gap-2">
        <BaseButton v-if="searchQuery" variant="secondary" :disabled="loading" @click="clearSearch">
          Clear
        </BaseButton>
        <BaseButton
          variant="secondary"
          :loading="loading"
          @click="loadTransactions(pagination.page)"
        >
          Refresh
        </BaseButton>
      </div>
    </div>

    <AlertBanner variant="error" :message="errorMessage" />

    <TransactionTable
      :transactions="transactions"
      :loading="loading"
      :empty-message="
        searchQuery.trim()
          ? 'No transactions matched your search.'
          : 'You have not made any transactions yet.'
      "
    />

    <PaginationBar :pagination="pagination" :loading="loading" @change="handlePageChange" />
  </div>
</template>
