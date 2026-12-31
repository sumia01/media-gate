<script setup lang="ts">
import { ArrowLeft } from 'lucide-vue-next'
import { computed, onMounted, watch } from 'vue'
import client from '@/api/client'
import DiscoverCardGrid from '@/components/media/DiscoverCardGrid.vue'
import DiscoverFilter from '@/components/media/DiscoverFilter.vue'
import DiscoverResultsStatus from '@/components/media/DiscoverResultsStatus.vue'
import { discoverKey, useDiscoverFilter } from '@/composables/useDiscoverFilter'
import { usePagedDiscover } from '@/composables/usePagedDiscover'
import { useWatchedLibrary } from '@/composables/useWatchedLibrary'
import type { DiscoverItem } from '@/types/api'

const props = defineProps<{
  category: 'trending' | 'popular-movies' | 'popular-series'
}>()

const title = computed(() => {
  switch (props.category) {
    case 'trending':
      return 'Trending This Week'
    case 'popular-movies':
      return 'Popular Movies'
    case 'popular-series':
      return 'Popular Series'
  }
})

const endpoint = computed(() => {
  switch (props.category) {
    case 'trending':
      return '/discover/trending' as const
    case 'popular-movies':
      return '/discover/popular-movies' as const
    case 'popular-series':
      return '/discover/popular-series' as const
  }
})

const {
  isWatched,
  isInLibrary,
  libraryMediaId,
  libraryReady,
  libraryLoading,
  libraryFailed,
  fetchWatched,
  fetchLibraryItems,
  goToPreview,
} = useWatchedLibrary()
const { hideInLibrary, filterReady, includeItem } = useDiscoverFilter(isInLibrary, libraryReady)

const { items, hiddenCount, loading, initialLoading, loadFailed, hasMore, sentinel, fetchPage, reset } =
  usePagedDiscover<DiscoverItem>(
    async (page, signal) => {
      const { data } = await client.GET(endpoint.value, {
        params: { query: { page } },
        signal,
      })
      return data
    },
    discoverKey,
    { include: includeItem, ready: () => filterReady.value, filterKey: () => hideInLibrary.value },
  )

watch(() => props.category, reset, { flush: 'post' })

onMounted(() => {
  fetchWatched()
  fetchLibraryItems()
})
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-xl font-semibold text-gray-100 tracking-tight">{{ title }}</h1>
      <router-link :to="{ name: 'home' }" class="text-sm text-violet-400 hover:text-violet-300 transition-colors">
        <ArrowLeft class="w-4 h-4 inline" /> Back
      </router-link>
    </div>

    <DiscoverFilter
      v-model:hide-in-library="hideInLibrary"
      :library-loading="libraryLoading"
      :library-failed="libraryFailed"
      @retry="fetchLibraryItems"
    />

    <!-- Skeleton grid / items grid -->
    <DiscoverCardGrid
      :items="items"
      :loading="(initialLoading && filterReady) || (hideInLibrary && libraryLoading)"
      :library-media-id="libraryMediaId"
      :is-in-library="isInLibrary"
      :is-watched="isWatched"
      @click="goToPreview"
    />

    <div ref="sentinel">
      <DiscoverResultsStatus
        :ready="filterReady"
        :loading="loading"
        :initial-loading="initialLoading"
        :load-failed="loadFailed"
        :has-more="hasMore"
        :item-count="items.length"
        :hidden-count="hiddenCount"
        @load-more="fetchPage"
      />
    </div>
  </div>
</template>
