<script setup lang="ts">
import { computed, ref } from 'vue'
import BrandLogo from './BrandLogo.vue'

type Mode = 'login' | 'signup'

const mode = ref<Mode>('signup')
const fullName = ref('')
const email = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const message = ref('')
const error = ref(false)
const submitted = ref(false)
const isSignup = computed(() => mode.value === 'signup')

function switchMode(next: Mode) {
  mode.value = next
  message.value = ''
  submitted.value = false
}

async function submitForm() {
  submitted.value = true
  message.value = ''
  if (isSignup.value && !fullName.value.trim()) return
  if (!email.value.trim() || password.value.length < 8) return

  loading.value = true
  error.value = false
  try {
    const response = await fetch(`${import.meta.env.VITE_API_URL || 'http://localhost:8080'}/api/auth/${mode.value}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ full_name: fullName.value.trim(), email: email.value.trim(), password: password.value }),
    })
    const data = await response.json()
    if (!response.ok) throw new Error(data.message || 'Something went wrong. Please try again.')
    localStorage.setItem('nutriva_token', data.token)
    localStorage.setItem('nutriva_user', JSON.stringify(data.user))
    message.value = isSignup.value ? 'Your account is ready. Welcome to NutriVa!' : `Welcome back, ${data.user.full_name}!`
  } catch (cause) {
    error.value = true
    message.value = cause instanceof TypeError ? 'Unable to connect to the server. Please check that the Go backend is running.' : cause instanceof Error ? cause.message : 'Something went wrong. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="flex min-h-screen flex-col items-center px-[clamp(40px,7.3vw,112px)] pt-12 pb-[22px] max-[900px]:px-12 max-[720px]:pt-7 max-[680px]:px-[25px] max-[680px]:pt-6">
    <div class="hidden w-full max-[680px]:block">
      <BrandLogo />
    </div>
    <div class="my-auto w-full max-w-[390px] max-[680px]:max-w-[420px] max-[680px]:py-8 min-[681px]:max-h-none">
      <div>
        <span class="text-[10px] font-bold tracking-[1.7px] text-muted-dark">{{ isSignup ? 'START YOUR JOURNEY' : 'GOOD TO HAVE YOU BACK' }}</span>
        <h2 class="mt-3 mb-2 font-display text-[29px] leading-tight font-bold tracking-[-1.15px] text-ink max-[680px]:text-[27px]">{{ isSignup ? 'Meet your healthiest self.' : 'Welcome back.' }}</h2>
        <p class="mb-6 text-[13px] text-muted">{{ isSignup ? 'Create an account and find your balance.' : 'Sign in to continue your wellness journey.' }}</p>
      </div>
      <div class="mb-6 grid grid-cols-2 rounded-[9px] bg-surface p-1" role="tablist" aria-label="Choose account type">
        <button type="button" role="tab" :aria-selected="isSignup" @click="switchMode('signup')"
          class="h-[38px] cursor-pointer rounded-md text-xs"
          :class="isSignup ? 'bg-white font-bold text-brand-800 shadow-sm dark:bg-night-panel dark:text-night-accent' : 'text-muted'">Create account</button>
        <button type="button" role="tab" :aria-selected="!isSignup" @click="switchMode('login')"
          class="h-[38px] cursor-pointer rounded-md text-xs"
          :class="!isSignup ? 'bg-white font-bold text-brand-800 shadow-sm dark:bg-night-panel dark:text-night-accent' : 'text-muted'">Sign in</button>
      </div>
      <form class="flex flex-col gap-4" @submit.prevent="submitForm" novalidate>
        <label v-if="isSignup" class="flex flex-col gap-1.5 text-[11px] font-semibold text-ink-soft">
          <span>Full name</span>
          <div class="flex h-[45px] items-center gap-3 rounded-[7px] border border-line px-3 focus-within:border-brand-500 focus-within:ring-3 focus-within:ring-brand-500/10">
            <svg class="size-[17px] shrink-0 stroke-muted-light" viewBox="0 0 24 24" fill="none" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="8" r="3.5"/><path d="M5 20c.6-3.3 3.3-5.5 7-5.5s6.4 2.2 7 5.5"/></svg>
            <input v-model="fullName" autocomplete="name" placeholder="What should we call you?" required class="h-full w-full min-w-0 bg-transparent text-xs font-normal text-ink outline-none placeholder:text-muted-faint" />
          </div>
          <small v-if="submitted && !fullName.trim()" class="text-[10px] font-medium text-error">Please enter your full name.</small>
        </label>
        <label class="flex flex-col gap-1.5 text-[11px] font-semibold text-ink-soft">
          <span>Email address</span>
          <div class="flex h-[45px] items-center gap-3 rounded-[7px] border border-line px-3 focus-within:border-brand-500 focus-within:ring-3 focus-within:ring-brand-500/10">
            <svg class="size-[17px] shrink-0 stroke-muted-light" viewBox="0 0 24 24" fill="none" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="3"/><path d="m5 7 7 5.5L19 7"/></svg>
            <input v-model="email" type="email" autocomplete="email" placeholder="name@email.com" required class="h-full w-full min-w-0 bg-transparent text-xs font-normal text-ink outline-none placeholder:text-muted-faint" />
          </div>
          <small v-if="submitted && !email.trim()" class="text-[10px] font-medium text-error">Please enter your email address.</small>
        </label>
        <label class="flex flex-col gap-1.5 text-[11px] font-semibold text-ink-soft">
          <span>Password</span>
          <div class="flex h-[45px] items-center gap-3 rounded-[7px] border border-line px-3 focus-within:border-brand-500 focus-within:ring-3 focus-within:ring-brand-500/10">
            <svg class="size-[17px] shrink-0 stroke-muted-light" viewBox="0 0 24 24" fill="none" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="4.5" y="10" width="15" height="11" rx="2.5"/><path d="M8 10V7a4 4 0 0 1 8 0v3m-4 5v2"/></svg>
            <input v-model="password" :type="showPassword ? 'text' : 'password'" :autocomplete="isSignup ? 'new-password' : 'current-password'" placeholder="At least 8 characters" required minlength="8" class="h-full w-full min-w-0 bg-transparent text-xs font-normal text-ink outline-none placeholder:text-muted-faint" />
            <button type="button" :aria-label="showPassword ? 'Hide password' : 'Show password'" @click="showPassword = !showPassword" class="grid cursor-pointer place-items-center p-1">
              <svg class="size-[17px] stroke-muted-light" viewBox="0 0 24 24" fill="none" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.8 12s3.2-6 9.2-6 9.2 6 9.2 6-3.2 6-9.2 6-9.2-6-9.2-6Z"/><circle cx="12" cy="12" r="2.5"/></svg>
            </button>
          </div>
          <small v-if="submitted && password.length < 8" class="text-[10px] font-medium text-error">Password must be at least 8 characters.</small>
        </label>
        <div v-if="!isSignup" class="flex items-center justify-between text-[10px]">
          <label class="flex cursor-pointer items-center gap-2 text-muted"><input type="checkbox" class="size-3.5 accent-brand-600" /> Remember me</label>
          <a href="#help" class="font-semibold text-brand-600 dark:text-night-accent">Forgot password?</a>
        </div>
        <button type="submit" :disabled="loading" class="mt-0.5 flex h-[46px] w-full cursor-pointer items-center justify-center gap-2 rounded-[7px] bg-brand-700 text-xs font-bold text-white shadow-md transition hover:-translate-y-px hover:bg-brand-800 disabled:cursor-wait disabled:opacity-65">
          {{ loading ? 'Please wait…' : isSignup ? 'Create your free account' : 'Sign in to your account' }}
          <svg class="size-4 stroke-current" viewBox="0 0 24 24" fill="none" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14m-6-6 6 6-6 6"/></svg>
        </button>
        <p v-if="message" role="status" class="rounded-md px-3 py-2.5 text-[11px] leading-relaxed" :class="error ? 'bg-error-surface text-error' : 'bg-success-surface text-brand-700 dark:text-night-accent'">{{ message }}</p>
      </form>
      <div class="my-4 flex items-center gap-3">
        <span class="h-px flex-1 bg-line"></span><small class="text-[10px] text-muted-light">or continue with</small><span class="h-px flex-1 bg-line"></span>
      </div>
      <button type="button" @click="message = 'Google sign-in is coming soon.'" class="flex h-11 w-full cursor-pointer items-center justify-center gap-2 rounded-[7px] border border-line text-[11px] font-semibold text-ink-soft hover:bg-surface-light">
        <svg class="size-4" viewBox="0 0 24 24" aria-hidden="true"><path class="fill-google-blue" d="M21.6 12.23c0-.71-.06-1.39-.18-2.05H12v3.88h5.38a4.6 4.6 0 0 1-2 3.02v2.52h3.24c1.9-1.75 2.98-4.32 2.98-7.37Z"/><path class="fill-google-green" d="M12 22c2.7 0 4.97-.9 6.62-2.4l-3.24-2.52c-.9.6-2.05.96-3.38.96-2.6 0-4.8-1.76-5.6-4.12H3.05v2.6A10 10 0 0 0 12 22Z"/><path class="fill-google-yellow" d="M6.4 13.92a6 6 0 0 1 0-3.84v-2.6H3.05a10 10 0 0 0 0 9.04l3.35-2.6Z"/><path class="fill-google-red" d="M12 5.96c1.47 0 2.8.5 3.82 1.5l2.87-2.87C16.96 2.95 14.7 2 12 2a10 10 0 0 0-8.95 5.48l3.35 2.6c.8-2.36 3-4.12 5.6-4.12Z"/></svg>
        Continue with Google
      </button>
      <p class="mt-4 text-center text-[9px] leading-[1.75] text-muted">By continuing, you agree to our <a href="#terms" class="font-semibold text-brand-600 dark:text-night-accent">Terms &amp; Conditions</a> and <a href="#privacy" class="font-semibold text-brand-600 dark:text-night-accent">Privacy Policy</a>.</p>
    </div>
    <footer class="flex w-full max-w-[390px] justify-between text-[9px] text-muted-light max-[680px]:max-w-[420px]">
      <span>© 2026 NutriVa Health</span><a href="#help" class="text-muted">Need help? <strong class="font-semibold text-brand-600 dark:text-night-accent">Contact us</strong></a>
    </footer>
  </section>
</template>
