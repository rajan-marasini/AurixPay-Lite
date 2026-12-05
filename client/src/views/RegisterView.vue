<script setup lang="ts">
import { reactive, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { ApiError } from "@/api/http";
import AuthCard from "@/components/auth/AuthCard.vue";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import FormInput from "@/components/ui/FormInput.vue";
import { registerSchema } from "@/schemas/auth";
import { useAuthStore } from "@/stores/auth";
import { mapZodErrors } from "@/utils/validation";

const router = useRouter();
const auth = useAuthStore();

const fullName = ref("");
const email = ref("");
const password = ref("");
const confirmPassword = ref("");
const loading = ref(false);
const serverError = ref("");

const errors = reactive({
  fullName: "",
  email: "",
  password: "",
  confirmPassword: "",
});

async function handleSubmit(): Promise<void> {
  serverError.value = "";
  errors.fullName = "";
  errors.email = "";
  errors.password = "";
  errors.confirmPassword = "";

  const parsed = registerSchema.safeParse({
    fullName: fullName.value,
    email: email.value,
    password: password.value,
    confirmPassword: confirmPassword.value,
  });

  if (!parsed.success) {
    mapZodErrors(parsed.error.issues, errors);
    return;
  }

  loading.value = true;
  try {
    await auth.register(parsed.data.fullName, parsed.data.email, parsed.data.password);
    await router.push({ path: "/login", query: { registered: "1" } });
  } catch (err) {
    serverError.value =
      err instanceof ApiError
        ? err.message
        : "Unable to create account right now. Please try again.";
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <AuthCard title="Create your account" subtitle="Register as an AurixPay Lite customer">
    <form class="space-y-4" novalidate @submit.prevent="handleSubmit">
      <AlertBanner variant="error" :message="serverError" />

      <FormInput
        id="register-name"
        v-model="fullName"
        label="Full name"
        placeholder="Alice Johnson"
        autocomplete="name"
        :error="errors.fullName"
        :disabled="loading"
      />

      <FormInput
        id="register-email"
        v-model="email"
        label="Email"
        type="email"
        placeholder="you@example.com"
        autocomplete="email"
        :error="errors.email"
        :disabled="loading"
      />

      <FormInput
        id="register-password"
        v-model="password"
        label="Password"
        type="password"
        placeholder="At least 6 characters"
        autocomplete="new-password"
        :error="errors.password"
        :disabled="loading"
      />

      <FormInput
        id="register-confirm-password"
        v-model="confirmPassword"
        label="Confirm password"
        type="password"
        placeholder="Re-enter your password"
        autocomplete="new-password"
        :error="errors.confirmPassword"
        :disabled="loading"
      />

      <BaseButton type="submit" :loading="loading" block>
        {{ loading ? "Creating account..." : "Create account" }}
      </BaseButton>
    </form>

    <template #footer>
      Already have an account?
      <RouterLink to="/login" class="font-medium text-primary hover:underline">
        Sign in
      </RouterLink>
    </template>
  </AuthCard>
</template>
