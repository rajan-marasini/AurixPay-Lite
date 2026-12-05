import { describe, it, expect, beforeEach } from "vitest";
import { mount } from "@vue/test-utils";
import { createPinia, setActivePinia } from "pinia";
import App from "../App.vue";
import router from "../router";
import { staffFilterSchema } from "../schemas/staff";
import { createTransferSchema } from "../schemas/transfer";
import LoginView from "../views/LoginView.vue";

describe("App & Auth views", () => {
  beforeEach(async () => {
    setActivePinia(createPinia());
    localStorage.clear();
    await router.push("/login");
    await router.isReady();
  });

  it("renders login view on /login", () => {
    const wrapper = mount(App, {
      global: {
        plugins: [createPinia(), router],
      },
    });
    expect(wrapper.text()).toContain("Sign in to your account");
  });

  it("shows validation errors on empty login submit", async () => {
    const wrapper = mount(LoginView, {
      global: {
        plugins: [createPinia(), router],
      },
    });
    await wrapper.find("form").trigger("submit");
    expect(wrapper.text()).toContain("Email is required");
    expect(wrapper.text()).toContain("Password is required");
  });

  it("validates transfer amount against available balance and precision", () => {
    const schema = createTransferSchema(500);

    const overBalance = schema.safeParse({
      beneficiaryId: "01938f10-0000-7000-8200-000000000001",
      amount: "600",
      description: "Test",
    });
    expect(overBalance.success).toBe(false);

    const valid = schema.safeParse({
      beneficiaryId: "01938f10-0000-7000-8200-000000000001",
      amount: 125.5,
      description: "Rent",
    });
    expect(valid.success).toBe(true);
  });

  it("validates staff date and amount range filters", () => {
    const invertedAmounts = staffFilterSchema.safeParse({
      status: "flagged",
      from: "2026-12-01",
      to: "2026-12-05",
      minAmount: 500,
      maxAmount: 100,
    });
    expect(invertedAmounts.success).toBe(false);

    const validFilters = staffFilterSchema.safeParse({
      status: "completed",
      from: "2026-12-01",
      to: "2026-12-05",
      minAmount: 50,
      maxAmount: 1000,
    });
    expect(validFilters.success).toBe(true);
  });
});
