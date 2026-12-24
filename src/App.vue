<script setup lang="ts">
import BrandPanel from './components/BrandPanel.vue'
import SignInPage from './components/signInPage.vue'
import ThemeToggle from './components/ThemeToggle.vue'
</script>

<template>
  <main class="relative grid min-h-screen bg-page min-[681px]:grid-cols-[minmax(340px,0.85fr)_minmax(430px,1.15fr)] min-[901px]:grid-cols-[minmax(420px,1fr)_minmax(520px,1fr)]">
    <ThemeToggle />
    <BrandPanel />
    <SignInPage />
  </main>
</template>
