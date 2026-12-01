import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { setImmediate } from 'node:timers/promises'
import { compileScript, parse } from '@vue/compiler-sfc'
import createClient from 'openapi-fetch'
import ts from 'typescript'
import * as Vue from 'vue'

test('release NFO only loads on open, rejects late results and allows retry', async (t) => {
  const pending = []
  const api = createClient({
    baseUrl: 'http://nfo.test',
    fetch(request) {
      const { promise, resolve } = Promise.withResolvers()
      pending.push({ request, resolve })
      return promise
    },
  })
  const { descriptor } = parse(
    readFileSync(new URL('../../components/media/ReleaseNfoButton.vue', import.meta.url), 'utf8'),
  )
  const { outputText } = ts.transpileModule(compileScript(descriptor, { id: 'release-nfo-test' }).content, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  })
  const exports = {}
  const modules = {
    vue: Vue,
    '@/api/client': { default: api },
    'lucide-vue-next': {},
  }
  new Function('require', 'exports', outputText)((name) => {
    assert.ok(name in modules, `unexpected import ${name}`)
    return modules[name]
  }, exports)
  const renderer = Vue.createRenderer({
    createComment: () => ({}),
    insert() {},
    remove() {},
    parentNode: () => null,
    nextSibling: () => null,
  })
  let state
  const app = renderer.createApp({
    setup() {
      state = exports.default.setup({ result: { indexerId: 7, nfoTorrentId: '88', title: 'Fixture' } }, { expose() {} })
      state.dialog.value = { showModal() {} }
      return () => null
    },
  })
  app.mount({})
  t.after(() => app.unmount())
  const focusStates = []
  state.closeButton.value = { focus: () => focusStates.push(state.status.value) }
  assert.equal(pending.length, 0)
  await state.showNfo()
  assert.equal(pending[0].request.url, 'http://nfo.test/indexers/7/nfo/88')
  assert.equal(state.status.value, 'loading')
  state.closeNfo()
  assert.equal(pending[0].request.signal.aborted, true)
  await state.showNfo()

  function respond(index, status, data) {
    pending[index].resolve(Response.json(data, { status }))
  }
  respond(0, 200, { text: 'late', release: { audio: [], subtitles: [] }, episodes: [] })
  await setImmediate()
  assert.equal(state.nfo.value, null)
  assert.equal(state.status.value, 'loading')

  respond(1, 502, { message: 'Synthetic failure' })
  await setImmediate()
  assert.equal(state.status.value, 'error')
  const retry = state.retryNfo()
  assert.deepEqual(focusStates, ['error'])
  assert.equal(state.status.value, 'loading')
  const tracks = { audio: ['eng'], subtitles: [{ language: 'hun', forced: true }] }
  const nfo = { text: 'fixture', release: { audio: [], subtitles: [] }, episodes: [{ episode: 'S06E01', tracks }] }
  respond(2, 200, nfo)
  await retry
  assert.equal(state.status.value, null)
  assert.deepEqual(state.summaries.value, nfo.episodes)
  assert.equal(state.audioLabel(tracks), 'English')
  assert.equal(state.subtitleLabel(tracks), 'Hungarian (forced)')
  state.closeNfo()
  await state.showNfo()
  assert.equal(pending.length, 3)
})
