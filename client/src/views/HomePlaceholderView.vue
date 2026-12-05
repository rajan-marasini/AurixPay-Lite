<script setup lang="ts">
import { useRouter } from 'vue-router'
import BaseButton from '@/components/ui/BaseButton.vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

async function handleLogout(): Promise<void> {
  await auth.logout()
  await router.push('/login')
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-bg px-4">
    <div class="w-full max-w-lg rounded-lg border border-border bg-surface p-6 shadow-xs space-y-4">
      <div class="flex items-center justify-between border-b border-border pb-3">
        <div>
          <h1 class="text-lg font-semibold text-text">Signed in as {{ auth.user?.full_name }}</h1>
          <p class="text-sm text-muted">{{ auth.user?.email }} ({{ auth.user?.role }})</p>
        </div>
        <BaseButton variant="secondary" @click="handleLogout">Sign out</BaseButton>
      </div>
      <p class="text-sm text-muted">
        Authentication and role guards are active. Customer and staff workspaces will be added in the next sub-steps.
      </p>
    </div>
  </div>
</template>
