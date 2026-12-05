<script setup lang="ts">
import { ApiError } from "@/api/http";
import AuthCard from "@/components/auth/AuthCard.vue";
import AlertBanner from "@/components/ui/AlertBanner.vue";
import BaseButton from "@/components/ui/BaseButton.vue";
import FormInput from "@/components/ui/FormInput.vue";
import { loginSchema } from "@/schemas/auth";
import { useAuthStore } from "@/stores/auth";
import { mapZodErrors } from "@/utils/validation";
import { computed, reactive, ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();

const email = ref("");
const password = ref("");
const loading = ref(false);
const serverError = ref("");

const errors = reactive({
  email: "",
  password: "",
});

const registeredNotice = computed(() =>
  route.query.registered === "1" ? "Account created. Please sign in." : ""
);

function fillDemo(demoEmail: string, demoPassword: string): void {
  email.value = demoEmail;
  password.value = demoPassword;
  errors.email = "";
  errors.password = "";
  serverError.value = "";
}

async function handleSubmit(): Promise<void> {
  serverError.value = "";
  errors.email = "";
  errors.password = "";

  const parsed = loginSchema.safeParse({
    email: email.value,
    password: password.value,
  });

  if (!parsed.success) {
    mapZodErrors(parsed.error.issues, errors);
    return;
  }

  loading.value = true;
  try {
    await auth.login(parsed.data.email, parsed.data.password);
    await router.push(auth.defaultRoute());
  } catch (err) {
    serverError.value =
      err instanceof ApiError ? err.message : "Unable to sign in right now. Please try again.";
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <AuthCard title="Sign in to your account" subtitle="Access your AurixPay Lite workspace">
    <form class="space-y-4" novalidate @submit.prevent="handleSubmit">
      <AlertBanner
        v-if="registeredNotice && !serverError"
        variant="success"
        :message="registeredNotice"
      />
      <AlertBanner variant="error" :message="serverError" />

      <FormInput
        id="login-email"
        v-model="email"
        label="Email"
        type="email"
        placeholder="alice@aurixpay.com"
        autocomplete="email"
        :error="errors.email"
        :disabled="loading"
      />

      <FormInput
        id="login-password"
        v-model="password"
        label="Password"
        type="password"
        placeholder="Enter your password"
        autocomplete="current-password"
        :error="errors.password"
        :disabled="loading"
      />

      <BaseButton type="submit" :loading="loading" block>
        {{ loading ? "Signing in..." : "Sign in" }}
      </BaseButton>
    </form>

    <div class="mt-5 border-t border-border pt-4">
      <p class="mb-2 text-xs font-medium text-muted">Demo accounts</p>
      <div class="grid grid-cols-2 gap-2">
        <BaseButton
          variant="secondary"
          :disabled="loading"
          @click="fillDemo('alice@aurixpay.com', 'Customer@123')"
        >
          Customer demo
        </BaseButton>
        <BaseButton
          variant="secondary"
          :disabled="loading"
          @click="fillDemo('staff@aurixpay.com', 'Staff@123')"
        >
          Staff demo
        </BaseButton>
      </div>
    </div>

    <template #footer>
      Don't have an account?
      <RouterLink to="/register" class="font-medium text-primary hover:underline">
        Create one
      </RouterLink>
    </template>
  </AuthCard>
</template>
