<script setup lang="ts">
import DiscoverCard from '@/components/media/DiscoverCard.vue'
import { discoverKey } from '@/composables/useDiscoverFilter'
import type { DiscoverItem } from '@/types/api'

withDefaults(
  defineProps<{
    items: DiscoverItem[]
    loading: boolean
    libraryMediaId: (item: DiscoverItem) => number | undefined
    isInLibrary: (item: DiscoverItem) => boolean
    isWatched: (item: DiscoverItem) => boolean
    skeletonCount?: number
  }>(),
  { skeletonCount: 20 },
)

const emit = defineEmits<{
  click: [item: DiscoverItem]
}>()
</script>

<template>
  <!-- Skeleton grid -->
  <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7 gap-5">
    <div v-for="n in skeletonCount" :key="n" class="animate-pulse">
      <div class="aspect-[2/3] rounded-lg bg-white/5" />
      <div class="mt-2 h-4 w-3/4 rounded bg-white/5" />
      <div class="mt-1 h-3 w-1/3 rounded bg-white/5" />
    </div>
  </div>

  <!-- Items grid -->
  <div v-else class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7 gap-5">
    <DiscoverCard
      v-for="item in items"
      :key="discoverKey(item)"
      :item="item"
      :media-id="libraryMediaId(item)"
      :in-library="isInLibrary(item)"
      :watched="isWatched(item)"
      @click="emit('click', item)"
    />
  </div>
</template>
