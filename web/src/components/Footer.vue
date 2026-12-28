<template>
  <footer class="footer">
    <p>
      © Open Marketly Project
      <BuildingStorefrontIcon class="footer-icon" />
      <span class="separator">|</span>
      <a href="https://github.com/dgyurics/marketly">View Source</a>
    </p>
  </footer>
</template>

<script setup lang="ts">
import { BuildingStorefrontIcon } from '@heroicons/vue/24/outline'
</script>

<style scoped>
.footer {
  width: 100%;
  box-sizing: border-box;
  padding: 15px 0;
  text-align: center;
  font-size: 14px;
  background: var(--surface-background);
  color: var(--muted-text-color);
  border-top: 1px solid var(--border-color);
  margin-top: auto;
  z-index: 1000;
  position: relative;
}

.separator {
  margin: 0 1rem;
  opacity: 0.5;
}

.footer-icon {
  width: 16px;
  height: 16px;
  display: inline-block;
  vertical-align: middle;
  margin-left: 0.5rem;
  stroke-width: 1.5;
}

a {
  color: inherit;
  text-decoration: none;
  transition: color 0.3s ease;
}

a:hover {
  color: var(--text-color);
}
</style>
