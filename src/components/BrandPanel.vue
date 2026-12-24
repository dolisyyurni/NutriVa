<script setup lang="ts">
import BrandLogo from './BrandLogo.vue'
</script>

<template>
  <section
    aria-label="About NutriVa"
    class="relative hidden min-h-screen flex-col justify-between overflow-hidden bg-[radial-gradient(ellipse_at_14%_88%,#b6d5ff8f,transparent_38%),linear-gradient(145deg,#eff6ff_2%,#dfecff_56%,#d2e4ff_100%)] px-[clamp(38px,6.6vw,102px)] pt-12 pb-8 min-[681px]:flex max-[900px]:px-9 max-[720px]:pt-7"
  >
    <svg class="pointer-events-none absolute inset-0 size-full opacity-15" aria-hidden="true">
      <filter id="brand-grain">
        <feTurbulence type="fractalNoise" baseFrequency=".85" numOctaves="3" stitchTiles="stitch" />
      </filter>
      <rect width="100%" height="100%" filter="url(#brand-grain)" opacity=".16" />
    </svg>
    <BrandLogo />
    <div class="relative z-10 -mt-3 max-w-[510px]">
      <span class="inline-flex items-center gap-2.5 text-[10px] font-bold tracking-[1.7px] text-[#526b8b]">
        <span class="size-[7px] rounded-full bg-[#4f8bd9] ring-4 ring-[#4f8bd921]"></span>
        YOUR WELLNESS, REIMAGINED
      </span>
      <h1 class="mt-6 mb-5 font-display text-[clamp(48px,5.3vw,76px)] leading-[1.11] font-semibold tracking-[-0.065em] text-[#193657] max-[900px]:text-[56px]">
        Feel better.<br />Live <em class="font-serif font-normal tracking-[-0.065em] text-[#2563b9]">healthier.</em><br />Every day.
      </h1>
      <p class="max-w-[385px] text-[15px] leading-[1.8] text-[#526b88]">
        Start your journey to a more balanced life with nutrition that understands what you need.
      </p>
      <div class="mt-10 flex items-center gap-3 border-t border-[#426caa29] pt-6">
        <div class="flex pl-0.5" aria-hidden="true">
          <span v-for="(initial, index) in ['R', 'A', 'D', '+']" :key="initial"
            class="-ml-[3px] grid size-[31px] place-items-center rounded-full border-2 border-[#dceaff] text-[10px] font-bold"
            :class="['bg-[#699bd6] text-white', 'bg-[#4278b5] text-white', 'bg-[#83a9dd] text-white', 'bg-[#eaf3ff] text-[#526b8b]'][index]">{{ initial }}</span>
        </div>
        <div><strong class="block text-[11px] text-[#294566]">12,000+</strong><small class="mt-0.5 block text-[9px] text-[#667d99]">people choosing a healthier life</small></div>
        <span class="mx-2 h-[30px] w-px bg-[#c4d7ef]"></span>
        <div><span class="text-[11px] tracking-[1px] text-[#3980d0]">★★★★★</span><small class="mt-0.5 block text-[9px] text-[#667d99]">4.9/5 rating</small></div>
      </div>
    </div>
    <div class="relative z-10 flex justify-between text-[8px] font-bold tracking-[1.2px] text-[#627d9d]">
      <span>01 — PERSONALIZED NUTRITION</span><span>JAKARTA, INDONESIA <span class="text-[#2864ad]">↗</span></span>
    </div>
    <div class="pointer-events-none absolute top-[14%] -right-[300px] size-[450px] rounded-full border border-[#3978c51f]"></div>
    <div class="pointer-events-none absolute top-[8%] -right-[360px] size-[570px] rounded-full border border-[#3978c51f]"></div>
  </section>
</template>
