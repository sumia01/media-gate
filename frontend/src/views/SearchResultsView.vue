<script setup lang="ts">
import { ArrowLeft, SearchX } from 'lucide-vue-next'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import client from '@/api/client'
import DiscoverCard from '@/components/media/DiscoverCard.vue'
import DiscoverFilter from '@/components/media/DiscoverFilter.vue'
import { discoverKey, useDiscoverFilter } from '@/composables/useDiscoverFilter'
import { useWatchedLibrary } from '@/composables/useWatchedLibrary'
import type { DiscoverItem } from '@/types/api'

const route = useRoute()
const router = useRouter()

const mediaType = computed(() => (route.query.mediaType === 'series' ? 'series' : 'movie') as 'movie' | 'series')
const query = computed(() => (typeof route.query.q === 'string' ? route.query.q.trim() : ''))

const items = ref<DiscoverItem[]>([])
const loading = ref(true)
const loadFailed = ref(false)
let request = 0
let controller: AbortController | undefined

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

const visibleItems = computed(() => (filterReady.value ? items.value.filter(includeItem) : []))
const hiddenCount = computed(() => (filterReady.value ? items.value.length - visibleItems.value.length : 0))

const emptyMessage = computed(() => {
  if (!query.value) return 'Enter a search term to browse results.'
  if (!filterReady.value) return libraryFailed.value ? 'Library membership unavailable.' : 'Checking your library...'
  if (hiddenCount.value > 0) return 'All results are already in your library.'
  return 'No results found. Try a different search.'
})

async function search() {
  if (!query.value) {
    items.value = []
    loading.value = false
    return
  }
  const currentRequest = ++request
  controller?.abort()
  controller = new AbortController()
  loading.value = true
  loadFailed.value = false
  try {
    const { data, error } = await client.GET('/search', {
      params: { query: { query: query.value, mediaType: mediaType.value } },
      signal: controller.signal,
    })
    if (currentRequest !== request || controller.signal.aborted) return
    if (error || !data) {
      loadFailed.value = true
      return
    }
    items.value = (data.candidates ?? []).map((candidate) => ({
      source: candidate.source,
      externalId: candidate.externalId,
      title: candidate.title,
      overview: candidate.overview,
      year: candidate.year,
      posterUrl: candidate.posterUrl,
      mediaType: mediaType.value,
    }))
  } catch {
    if (currentRequest === request && !controller.signal.aborted) loadFailed.value = true
  } finally {
    if (currentRequest === request && !controller.signal.aborted) loading.value = false
  }
}

watch(
  () => `${route.query.q ?? ''}:${mediaType.value}`,
  () => {
    if (route.name !== 'search-results') return
    void search()
  },
  { flush: 'post' },
)

onMounted(() => {
  void search()
  void fetchWatched()
  void fetchLibraryItems()
})

onUnmounted(() => controller?.abort())
</script>

<template>
  <div>
    <div class="mb-6 flex items-center justify-between gap-4">
      <div class="min-w-0">
        <h1 class="truncate text-xl font-semibold text-gray-100 tracking-tight">
          Search: &ldquo;{{ query }}&rdquo;
        </h1>
        <p class="mt-1 text-sm text-gray-500">{{ mediaType === 'movie' ? 'Movies' : 'Series' }}</p>
      </div>
      <button
        type="button"
        class="flex-shrink-0 text-sm text-violet-400 transition-colors hover:text-violet-300 focus-visible:outline-2 focus-visible:outline-violet-400"
        @click="router.back()"
      >
        <ArrowLeft class="h-4 w-4 inline" /> Back
      </button>
    </div>

    <DiscoverFilter
      v-model:hide-in-library="hideInLibrary"
      :library-loading="libraryLoading"
      :library-failed="libraryFailed"
      @retry="fetchLibraryItems"
    />

    <!-- Skeleton grid on initial load -->
    <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7 gap-5">
      <div v-for="n in 20" :key="n" class="animate-pulse">
        <div class="aspect-[2/3] rounded-lg bg-white/5" />
        <div class="mt-2 h-4 w-3/4 rounded bg-white/5" />
        <div class="mt-1 h-3 w-1/3 rounded bg-white/5" />
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="loadFailed" role="alert" class="rounded-xl border border-amber-500/20 bg-amber-500/5 p-8 text-center">
      <p class="text-sm text-amber-300">Search failed. Please try again.</p>
      <button
        type="button"
        class="mt-4 rounded-lg border border-violet-500/30 bg-violet-600/10 px-4 py-2 text-sm text-violet-300 transition-colors hover:bg-violet-600/20 focus-visible:outline-2 focus-visible:outline-violet-400"
        @click="search"
      >
        Retry
      </button>
    </div>

    <!-- Empty -->
    <div v-else-if="!visibleItems.length" class="rounded-xl border border-violet-900/20 bg-violet-950/10 px-6 py-10 text-center">
      <SearchX class="mx-auto mb-3 h-7 w-7 text-gray-500" />
      <p class="text-sm font-medium text-gray-300">{{ emptyMessage }}</p>
    </div>

    <!-- Items grid -->
    <div v-else class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7 gap-5">
      <DiscoverCard
        v-for="item in visibleItems"
        :key="discoverKey(item)"
        :item="item"
        :media-id="libraryMediaId(item)"
        :in-library="isInLibrary(item)"
        :watched="isWatched(item)"
        @click="goToPreview(item)"
      />
    </div>
  </div>
</template>
