<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
  <div class="rounded-lg border border-border bg-surface p-6 shadow-xs">
    <h1 class="text-lg font-semibold capitalize text-text">{{ route.name }}</h1>
    <p class="mt-1 text-sm text-muted">This page will be added in the next sub-step.</p>
  </div>
</template>
