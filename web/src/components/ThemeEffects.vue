<template>
  <div v-if="effect !== 'none'" class="theme-effects" aria-hidden="true">
    <div v-if="effect === 'snow' || effect === 'christmas'" class="snowfall">
      <span v-for="(flake, index) in snowflakes" :key="index" :style="flake"></span>
    </div>

    <svg
      v-if="effect === 'christmas'"
      class="christmas-tree"
      viewBox="0 0 80 100"
      role="presentation"
    >
      <path d="M40 5 27 28h8L20 48h12L12 71h56L48 48h12L45 28h8L40 5Z" fill="#39724b" />
      <path d="M35 68h10v19H35z" fill="#79543a" />
      <path
        d="m40 0 2.2 4.5 5 .7-3.6 3.5.9 5-4.5-2.4-4.5 2.4.9-5-3.6-3.5 5-.7L40 0Z"
        fill="#e9bd57"
      />
      <circle cx="39" cy="32" r="3" fill="#e85d55" />
      <circle cx="29" cy="52" r="3" fill="#e9bd57" />
      <circle cx="49" cy="52" r="3" fill="#e85d55" />
      <circle cx="38" cy="66" r="3" fill="#e9bd57" />
      <circle cx="53" cy="67" r="3" fill="#e85d55" />
    </svg>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ effect?: 'none' | 'snow' | 'christmas' }>(), {
  effect: 'none',
})

const snowflakes = Array.from({ length: 24 }, (_, index) => ({
  left: `${(index * 37) % 100}%`,
  width: `${3 + (index % 4)}px`,
  height: `${3 + (index % 4)}px`,
  animationDuration: `${8 + (index % 7)}s`,
  animationDelay: `${-(index % 15)}s`,
  '--drift': `${(index % 5) * 12 - 24}px`,
}))
</script>

<style scoped>
.theme-effects {
  position: fixed;
  z-index: 1001;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
}
.snowfall {
  position: absolute;
  inset: 0;
}
.snowfall span {
  position: absolute;
  top: -8px;
  border-radius: 50%;
  background: white;
  box-shadow: 0 0 2px rgba(40, 70, 100, 0.7);
  animation: snowfall linear infinite;
}
.christmas-tree {
  position: absolute;
  bottom: 12px;
  left: 12px;
  width: 64px;
  height: 80px;
  filter: drop-shadow(0 2px 3px rgba(0, 0, 0, 0.25));
}
@keyframes snowfall {
  to {
    transform: translate3d(var(--drift), calc(100vh + 16px), 0);
  }
}
@media (prefers-reduced-motion: reduce) {
  .snowfall {
    display: none;
  }
}
</style>
