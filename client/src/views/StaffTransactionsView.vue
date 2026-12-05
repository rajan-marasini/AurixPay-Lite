<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiError } from '@/api/http'
import { approveTransaction, fetchStaffTransactions, flagTransaction } from '@/api/staff'
import StaffFilterBar from '@/components/staff/StaffFilterBar.vue'
import StaffTransactionTable from '@/components/staff/StaffTransactionTable.vue'
import AlertBanner from '@/components/ui/AlertBanner.vue'
import PaginationBar from '@/components/ui/PaginationBar.vue'
import type { StaffFilterParsed } from '@/schemas/staff'
import type { PaginationMeta, Transaction } from '@/types/api'

const PAGE_LIMIT = 10

const transactions = ref<Transaction[]>([])
const pagination = ref<PaginationMeta>({
  page: 1,
  limit: PAGE_LIMIT,
  total: 0,
  total_pages: 0,
})
const activeFilters = ref<StaffFilterParsed>({
  status: '',
  from: '',
  to: '',
  minAmount: undefined,
  maxAmount: undefined,
})

const loading = ref(true)
const actingId = ref<string | null>(null)
const errorMessage = ref('')
const successMessage = ref('')

async function loadTransactions(page = 1): Promise<void> {
  loading.value = true
  errorMessage.value = ''

  try {
    const res = await fetchStaffTransactions({
      page,
      limit: PAGE_LIMIT,
      status: activeFilters.value.status,
      from: activeFilters.value.from || undefined,
      to: activeFilters.value.to || undefined,
      min_amount: activeFilters.value.minAmount,
      max_amount: activeFilters.value.maxAmount,
    })
    transactions.value = res.items ?? []
    pagination.value = res.pagination
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError ? err.message : 'Unable to load transactions right now.'
  } finally {
    loading.value = false
  }
}

function handleApplyFilters(filters: StaffFilterParsed): void {
  successMessage.value = ''
  activeFilters.value = filters
  void loadTransactions(1)
}

function handleResetFilters(): void {
  successMessage.value = ''
  activeFilters.value = {
    status: '',
    from: '',
    to: '',
    minAmount: undefined,
    maxAmount: undefined,
  }
  void loadTransactions(1)
}

async function handleReview(id: string, action: 'flag' | 'approve'): Promise<void> {
  errorMessage.value = ''
  successMessage.value = ''
  actingId.value = `${id}:${action}`

  try {
    const updated =
      action === 'flag' ? await flagTransaction(id) : await approveTransaction(id)
    transactions.value = transactions.value.map((tx) => (tx.id === id ? updated : tx))
    successMessage.value = `Transaction ${updated.reference_number} marked as ${updated.status}.`
  } catch (err) {
    errorMessage.value =
      err instanceof ApiError ? err.message : 'Unable to update transaction status.'
  } finally {
    actingId.value = null
  }
}

onMounted(() => {
  void loadTransactions(1)
})
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold text-text">All Transactions</h1>
      <p class="text-sm text-muted">
        Filter customer transfers and flag or approve transactions
      </p>
    </div>

    <StaffFilterBar
      :loading="loading"
      @apply="handleApplyFilters"
      @reset="handleResetFilters"
    />

    <AlertBanner variant="success" :message="successMessage" />
    <AlertBanner variant="error" :message="errorMessage" />

    <StaffTransactionTable
      :transactions="transactions"
      :loading="loading"
      :acting-id="actingId"
      @flag="(id) => handleReview(id, 'flag')"
      @approve="(id) => handleReview(id, 'approve')"
    />

    <PaginationBar
      :pagination="pagination"
      :loading="loading"
      @change="(page) => loadTransactions(page)"
    />
  </div>
</template>
