<script setup lang="ts">
import { X } from 'lucide-vue-next'
import { computed, nextTick, onUnmounted, ref, useId } from 'vue'
import client from '@/api/client'
import type { NfoTracks, ReleaseNfo, TorrentResult } from '@/types/api'

const props = defineProps<{ result: TorrentResult }>()
const headingId = useId()
const dialog = ref<HTMLDialogElement | null>(null)
const closeButton = ref<HTMLButtonElement | null>(null)
const open = ref(false)
const nfo = ref<ReleaseNfo | null>(null)
const status = ref<'loading' | 'missing' | 'error' | null>(null)
let request: AbortController | null = null

const languages = computed(() => new Intl.DisplayNames(['en'], { type: 'language' }))
const summaries = computed(() => {
  if (!nfo.value) return []
  const { release, episodes } = nfo.value
  if (episodes.length && !release.audio.length && !release.subtitles.length) return episodes
  return [{ episode: 'Release-level / unassigned', tracks: release }, ...episodes]
})

function audioLabel(tracks: NfoTracks): string {
  return tracks.audio.map((code) => languages.value.of(code) ?? code).join(', ') || 'Unknown'
}

function subtitleLabel(tracks: NfoTracks): string {
  return (
    tracks.subtitles
      .map(({ language, forced }) => `${languages.value.of(language) ?? language}${forced ? ' (forced)' : ''}`)
      .join(', ') || 'Unknown'
  )
}

async function loadNfo() {
  const { indexerId, nfoTorrentId } = props.result
  if (!nfoTorrentId || request) return
  const controller = new AbortController()
  request = controller
  status.value = 'loading'
  try {
    const { data, response } = await client.GET('/indexers/{id}/nfo/{torrentId}', {
      params: { path: { id: indexerId, torrentId: nfoTorrentId } },
      signal: controller.signal,
      cache: 'no-store',
    })
    if (controller.signal.aborted) return
    if (data) {
      nfo.value = data
      status.value = null
    } else {
      status.value = response.status === 404 ? 'missing' : 'error'
    }
  } catch {
    if (!controller.signal.aborted) status.value = 'error'
  } finally {
    if (request === controller) request = null
  }
}

async function showNfo() {
  if (open.value) return
  open.value = true
  if (!nfo.value) status.value = 'loading'
  await nextTick()
  if (!dialog.value) return
  dialog.value.showModal()
  if (!nfo.value) void loadNfo()
}

function retryNfo() {
  closeButton.value?.focus()
  return loadNfo()
}

function closeNfo() {
  request?.abort()
  request = null
  open.value = false
}

onUnmounted(() => request?.abort())
</script>

<template>
  <button
    type="button"
    aria-haspopup="dialog"
    class="mt-1 px-2 py-1 rounded-md text-xs font-medium text-violet-300 hover:bg-violet-600/15 hover:text-violet-200 focus-visible:outline-2 focus-visible:outline-violet-400"
    @click="showNfo"
  >
    Audio &amp; subtitles
  </button>

  <Teleport to="body">
    <dialog
      v-if="open"
      ref="dialog"
      :aria-labelledby="headingId"
      class="fixed inset-0 m-auto w-[calc(100%-1.5rem)] max-w-2xl max-h-[90dvh] overflow-hidden rounded-xl border border-violet-900/30 bg-[#0f1225] text-gray-100 shadow-2xl backdrop:bg-black/70"
      @keydown.esc.stop
      @click.self="dialog?.close()"
      @close="closeNfo"
    >
      <div class="flex max-h-[90dvh] min-h-0 flex-col">
        <header class="flex items-start gap-3 border-b border-violet-900/30 px-4 py-3 sm:px-5">
          <div class="min-w-0 flex-1">
            <h2 :id="headingId" class="font-semibold">Audio &amp; subtitles</h2>
            <p :title="result.title" class="truncate text-xs text-gray-400">{{ result.title }}</p>
          </div>
          <button
            ref="closeButton"
            type="button"
            aria-label="Close NFO"
            autofocus
            class="shrink-0 rounded-md p-2 text-gray-400 hover:bg-violet-600/15 hover:text-gray-100"
            @click="dialog?.close()"
          >
            <X class="size-4" />
          </button>
        </header>

        <div class="min-w-0 overflow-y-auto overscroll-contain space-y-4 px-4 py-4 sm:px-5">
          <p v-if="status === 'loading'" role="status" class="text-sm text-gray-400">Loading NFO…</p>
          <p v-else-if="status === 'missing'" role="status" class="text-sm text-gray-400">
            No NFO is available for this result.
          </p>
          <div v-else-if="status === 'error'" class="space-y-2">
            <p role="alert" class="text-sm text-red-300">Could not load NFO from the tracker.</p>
            <button
              type="button"
              class="rounded-md bg-violet-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-violet-500"
              @click="retryNfo"
            >
              Retry
            </button>
          </div>

          <template v-else-if="nfo">
            <p class="text-xs text-gray-400">
              Languages reported by the NFO. Release-level entries and unlisted episodes have no confirmed episode coverage.
            </p>
            <div v-for="summary in summaries" :key="summary.episode" class="rounded-lg border border-violet-900/30 bg-[#161b2e] p-3">
              <h3 class="mb-1.5 text-xs font-semibold text-violet-300">{{ summary.episode }}</h3>
              <dl class="grid grid-cols-[5rem_minmax(0,1fr)] gap-x-2 gap-y-1 text-sm">
                <dt class="text-gray-400">Audio</dt>
                <dd>{{ audioLabel(summary.tracks) }}</dd>
                <dt class="text-gray-400">Subtitles</dt>
                <dd>{{ subtitleLabel(summary.tracks) }}</dd>
              </dl>
            </div>
            <details class="rounded-lg border border-violet-900/30 bg-[#0c0f1a]">
              <summary class="cursor-pointer px-3 py-2 text-sm text-violet-300">Original NFO</summary>
              <pre tabindex="0" class="overflow-x-auto px-3 pb-3 text-xs text-gray-300">{{ nfo.text }}</pre>
            </details>
          </template>
        </div>
      </div>
    </dialog>
  </Teleport>
</template>
