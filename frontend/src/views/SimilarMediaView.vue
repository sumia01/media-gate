<script setup lang="ts">
import { ArrowLeft } from 'lucide-vue-next'
import { computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import client from '@/api/client'
import DiscoverCardGrid from '@/components/media/DiscoverCardGrid.vue'
import DiscoverFilter from '@/components/media/DiscoverFilter.vue'
import DiscoverResultsStatus from '@/components/media/DiscoverResultsStatus.vue'
import { discoverKey, useDiscoverFilter } from '@/composables/useDiscoverFilter'
import { usePagedDiscover } from '@/composables/usePagedDiscover'
import { useWatchedLibrary } from '@/composables/useWatchedLibrary'
import type { DiscoverItem } from '@/types/api'

const props = defineProps<{
  source: string
  externalId: string
}>()

const route = useRoute()
const router = useRouter()

const sourceParam = computed(() => (props.source === 'tvdb' ? 'tvdb' : 'tmdb') as 'tmdb' | 'tvdb')
const mediaType = computed(() => (route.query.mediaType === 'series' ? 'series' : 'movie') as 'movie' | 'series')

const title = computed(() => {
  const t = route.query.title
  return typeof t === 'string' && t ? `Similar to ${t}` : 'Similar Titles'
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
      const { data } = await client.GET('/discover/similar/{source}/{externalId}', {
        params: {
          path: { source: sourceParam.value, externalId: Number(props.externalId) },
          query: { mediaType: mediaType.value, page },
        },
        signal,
      })
      return data
    },
    discoverKey,
    { include: includeItem, ready: () => filterReady.value, filterKey: () => hideInLibrary.value },
  )

// Refetch when the route points at a different origin title while this
// component instance is reused. The route-name guard keeps the watcher from
// firing on the way OUT of the page, when route.query already belongs to the
// next route but this component is still mounted.
watch(
  () => `${props.source}:${props.externalId}:${mediaType.value}`,
  () => {
    if (route.name !== 'discover-similar') return
    reset()
  },
  { flush: 'post' },
)

onMounted(() => {
  fetchWatched()
  fetchLibraryItems()
})
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-xl font-semibold text-gray-100 tracking-tight">{{ title }}</h1>
      <button
        class="text-sm text-violet-400 hover:text-violet-300 transition-colors"
        @click="router.back()"
      >
        <ArrowLeft class="w-4 h-4 inline" /> Back
      </button>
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
        empty-title="No similar titles found"
        @load-more="fetchPage"
      />
    </div>
  </div>
</template>
