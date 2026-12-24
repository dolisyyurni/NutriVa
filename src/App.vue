<script setup lang="ts">
import BrandPanel from './components/BrandPanel.vue'
import SignInPage from './components/signInPage.vue'
</script>

<template>
  <main class="grid min-h-screen bg-white min-[681px]:grid-cols-[minmax(340px,0.85fr)_minmax(430px,1.15fr)] min-[901px]:grid-cols-[minmax(420px,1fr)_minmax(520px,1fr)]">
    <BrandPanel />
    <SignInPage />
  </main>
</template>
