<template>
  <div class="home">
    <section class="hero-wrapper">
      <div class="hero">
        <div class="hero-inner">
          <p class="hero-eyebrow">A little discovery. A great find.</p>
          <h1 class="hero-title">Your next favorite<br />is here</h1>
          <div class="hero-actions">
            <router-link class="hero-btn" to="/new"
              >Discover what's new <ArrowRightIcon
            /></router-link>
          </div>
        </div>
        <div class="hero-art" aria-hidden="true"></div>
      </div>
    </section>

    <section class="products" aria-labelledby="featured-heading">
      <div class="section-heading">
        <div>
          <p class="section-eyebrow">Some inspiration for your day…</p>
          <h2 id="featured-heading">Find your next favorite</h2>
        </div>
        <router-link to="/new">Shop all <ArrowRightIcon /></router-link>
      </div>
      <div class="product-grid">
        <ProductTile v-for="product in products" :key="product.id" :product="product" />
      </div>
      <IntersectionTrigger @intersect="fetchProducts" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { ArrowRightIcon } from '@heroicons/vue/24/outline'
import { ref, onMounted } from 'vue'

import IntersectionTrigger from '@/components/IntersectionTrigger.vue'
import ProductTile from '@/components/ProductTile.vue'
import { getProducts } from '@/services/api'
import type { Product, ProductFilters } from '@/types'

const products = ref<Product[]>([])
const page = ref(1)
const hasMore = ref(true)
const isLoading = ref(false)

const fetchProducts = async () => {
  if (isLoading.value || !hasMore.value) return
  isLoading.value = true

  try {
    const filters: ProductFilters = {
      page: page.value,
      limit: 12,
      featured: true,
    }

    const response = await getProducts(filters)
    if (response.length === 0) {
      hasMore.value = false
    } else {
      products.value.push(...response)
      page.value += 1
    }
  } catch (error) {
    console.error('Error fetching products:', error)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchProducts()
})
</script>

<style scoped>
.home {
  width: 100%;
}
.hero-wrapper,
.products {
  max-width: 1280px;
  margin: 0 auto;
  padding: 0 32px;
}
.hero-wrapper {
  padding-top: 28px;
}
.hero {
  display: grid;
  grid-template-columns: 1fr 1fr;
  min-height: 320px;
  background: #eae5dd;
  border-radius: var(--panel-radius);
  overflow: hidden;
}
.hero-inner {
  align-self: center;
  padding: 40px 64px;
}
.hero-eyebrow,
.section-eyebrow {
  font-size: 13px;
  font-weight: 600;
  color: var(--accent-text-color);
  margin-bottom: 14px;
}
.hero-eyebrow {
  color: #75665b;
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
.hero-title {
  font-size: clamp(30px, 3.5vw, 44px);
  font-weight: 300;
  letter-spacing: -1px;
  line-height: 1.2;
  color: #514a45;
}
.hero-actions {
  display: flex;
  margin-top: 30px;
}
.hero-btn {
  display: inline-flex;
  align-items: center;
  gap: 14px;
  background: #79685e;
  color: #fff;
  border-radius: var(--control-radius);
  padding: 13px 20px;
  font-size: 14px;
  font-weight: 600;
  transition: background-color 0.2s ease;
}
.hero-btn:hover {
  background: #625248;
  color: #fff;
}
.hero-art {
  min-height: 100%;
  background: url('@/assets/home-hero-digital.jpg') center center / cover no-repeat;
}
.section-heading > a {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-weight: 600;
}
.hero-btn svg,
.section-heading svg {
  width: 17px;
  height: 17px;
}
.products {
  padding-top: 40px;
  padding-bottom: 64px;
}
.section-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 28px;
}
.section-eyebrow {
  color: var(--muted-text-color);
  font-weight: 400;
  margin-bottom: 6px;
}
.section-heading h2 {
  color: var(--display-text-color);
  text-align: left;
  font-size: 24px;
  font-weight: 300;
  letter-spacing: -0.4px;
  margin: 0;
}
.section-heading > a {
  font-size: 13px;
  white-space: nowrap;
}
.product-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 36px 24px;
}
@media (max-width: 900px) {
  .hero-inner {
    padding: 40px;
  }
  .product-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media (max-width: 600px) {
  .hero-wrapper,
  .products {
    padding-left: 16px;
    padding-right: 16px;
  }
  .hero-wrapper {
    padding-top: 16px;
  }
  .hero {
    grid-template-columns: 1fr;
    min-height: auto;
  }
  .hero-inner {
    padding: 36px 24px;
  }
  .hero-art {
    min-height: 220px;
  }
  .products {
    padding-top: 28px;
  }
  .section-heading h2 {
    font-size: 21px;
  }
  .product-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 24px 12px;
  }
}
</style>
