<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'

const storageKey = 'nutriva-theme'
const systemTheme = window.matchMedia('(prefers-color-scheme: dark)')
const savedTheme = localStorage.getItem(storageKey)
const hasPreference = ref(savedTheme === 'dark' || savedTheme === 'light')
const isDark = ref(hasPreference.value ? savedTheme === 'dark' : systemTheme.matches)

function applyTheme() {
  document.documentElement.classList.toggle('dark', isDark.value)
}

function toggleTheme() {
  isDark.value = !isDark.value
  hasPreference.value = true
  localStorage.setItem(storageKey, isDark.value ? 'dark' : 'light')
  applyTheme()
}

function syncSystemTheme(event: MediaQueryListEvent) {
  if (hasPreference.value) return
  isDark.value = event.matches
  applyTheme()
}

applyTheme()
onMounted(() => systemTheme.addEventListener('change', syncSystemTheme))
onUnmounted(() => systemTheme.removeEventListener('change', syncSystemTheme))
</script>

<template>
  <button
    type="button"
    class="absolute top-6 right-6 z-20 grid size-10 cursor-pointer place-items-center rounded-full border border-line bg-page text-ink-soft shadow-sm transition hover:bg-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-500"
    :aria-label="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
    :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
    :aria-pressed="isDark"
    @click="toggleTheme"
  >
    <svg v-if="isDark" class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" aria-hidden="true">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M19 5l-1.5 1.5m-11 11L5 19" />
    </svg>
    <svg v-else class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M20.5 14.3A8.5 8.5 0 0 1 9.7 3.5a8.5 8.5 0 1 0 10.8 10.8Z" />
    </svg>
  </button>
</template>
