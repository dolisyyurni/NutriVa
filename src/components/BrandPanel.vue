<script setup lang="ts">
import BrandLogo from './BrandLogo.vue'
</script>

<template>
  <section
    aria-label="About NutriVa"
    class="relative hidden min-h-screen flex-col justify-between overflow-hidden brand-panel-background px-[clamp(38px,6.6vw,102px)] pt-12 pb-8 min-[681px]:flex max-[900px]:px-9 max-[720px]:pt-7"
  >
    <svg class="pointer-events-none absolute inset-0 size-full opacity-15" aria-hidden="true">
      <filter id="brand-grain">
        <feTurbulence type="fractalNoise" baseFrequency=".85" numOctaves="3" stitchTiles="stitch" />
      </filter>
      <rect width="100%" height="100%" filter="url(#brand-grain)" opacity=".16" />
    </svg>
    <BrandLogo />
    <div class="relative z-10 -mt-3 max-w-[510px]">
      <span class="inline-flex items-center gap-2.5 text-[10px] font-bold tracking-[1.7px] text-muted-dark">
        <span class="size-[7px] rounded-full bg-brand-400 ring-4 ring-brand-400/15"></span>
        YOUR WELLNESS, REIMAGINED
      </span>
      <h1 class="mt-6 mb-5 font-display text-[clamp(48px,5.3vw,76px)] leading-[1.11] font-semibold tracking-[-0.065em] text-brand-900 dark:text-ink max-[900px]:text-[56px]">
        Feel better.<br />Live <em class="font-serif font-normal tracking-[-0.065em] text-brand-600 dark:text-night-accent">healthier.</em><br />Every day.
      </h1>
      <p class="max-w-[385px] text-[15px] leading-[1.8] text-muted-dark">
        Start your journey to a more balanced life with nutrition that understands what you need.
      </p>
      <div class="mt-10 flex items-center gap-3 border-t border-brand-700/15 pt-6">
        <div class="flex pl-0.5" aria-hidden="true">
          <span v-for="(initial, index) in ['R', 'A', 'D', '+']" :key="initial"
            class="-ml-[3px] grid size-[31px] place-items-center rounded-full border-2 border-brand-100 text-[10px] font-bold dark:border-night-panel"
            :class="['bg-brand-400 text-white', 'bg-brand-500 text-white', 'bg-brand-300 text-white', 'bg-brand-50 text-muted-dark dark:bg-night-panel-end dark:text-night-accent'][index]">{{ initial }}</span>
        </div>
        <div><strong class="block text-[11px] text-ink-soft">12,000+</strong><small class="mt-0.5 block text-[9px] text-muted-dark">people choosing a healthier life</small></div>
        <span class="mx-2 h-[30px] w-px bg-line"></span>
        <div><span class="text-[11px] tracking-[1px] text-brand-500 dark:text-night-accent">★★★★★</span><small class="mt-0.5 block text-[9px] text-muted-dark">4.9/5 rating</small></div>
      </div>
    </div>
    <div class="relative z-10 flex justify-between text-[8px] font-bold tracking-[1.2px] text-muted-dark">
      <span>01 — PERSONALIZED NUTRITION</span><span>JAKARTA, INDONESIA <span class="text-brand-600">↗</span></span>
    </div>
    <div class="pointer-events-none absolute top-[14%] -right-[300px] size-[450px] rounded-full border border-brand-500/15"></div>
    <div class="pointer-events-none absolute top-[8%] -right-[360px] size-[570px] rounded-full border border-brand-500/15"></div>
  </section>
</template>
