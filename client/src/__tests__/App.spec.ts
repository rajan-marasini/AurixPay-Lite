import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import App from '../App.vue'
import router from '../router'
import LoginView from '../views/LoginView.vue'

describe('App & Auth views', () => {
  beforeEach(async () => {
    setActivePinia(createPinia())
    localStorage.clear()
    await router.push('/login')
    await router.isReady()
  })

  it('renders login view on /login', () => {
    const wrapper = mount(App, {
      global: {
        plugins: [createPinia(), router],
      },
    })
    expect(wrapper.text()).toContain('Sign in to your account')
  })

  it('shows validation errors on empty login submit', async () => {
    const wrapper = mount(LoginView, {
      global: {
        plugins: [createPinia(), router],
      },
    })
    await wrapper.find('form').trigger('submit')
    expect(wrapper.text()).toContain('Email is required')
    expect(wrapper.text()).toContain('Password is required')
  })
})
