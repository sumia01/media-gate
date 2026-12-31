import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { setImmediate } from 'node:timers/promises'
import { compileScript, parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import * as Vue from 'vue'

const { descriptor } = parse(readFileSync(new URL('../../views/SearchResultsView.vue', import.meta.url), 'utf8'))
const compiled = compileScript(descriptor, {
  id: 'search-results-test',
  inlineTemplate: true,
  templateOptions: { compilerOptions: { hoistStatic: false } },
})
const { outputText } = ts.transpileModule(compiled.content, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
})

function node(type, text = '') {
  return { type, text, props: {}, children: [], parent: null }
}

const renderer = Vue.createRenderer({
  createElement: node,
  createText: (text) => node('text', text),
  createComment: () => node('comment'),
  insert(child, parent, anchor = null) {
    child.parent = parent
    const index = anchor ? parent.children.indexOf(anchor) : -1
    parent.children.splice(index < 0 ? parent.children.length : index, 0, child)
  },
  remove(child) {
    const siblings = child.parent?.children
    if (siblings) siblings.splice(siblings.indexOf(child), 1)
  },
  setText: (child, text) => {
    child.text = text
  },
  setElementText(child, text) {
    child.text = text
    child.children = []
  },
  patchProp: (child, key, _previous, value) => {
    child.props[key] = value
  },
  parentNode: (child) => child.parent,
  nextSibling: (child) => child.parent?.children[child.parent.children.indexOf(child) + 1] ?? null,
})

function textContent(root) {
  return `${root.text || ''} ${root.children.map(textContent).join(' ')}`
}

function findAll(root, predicate, found = []) {
  if (predicate(root)) found.push(root)
  for (const child of root.children) findAll(child, predicate, found)
  return found
}

const icon = Vue.defineComponent({ setup: () => () => Vue.h('i') })

async function mountView(t, route) {
  const exports = {}
  const requests = []
  const api = {
    async GET(path, options) {
      requests.push({ path, options })
      return {
        data: {
          candidates: [
            { source: 'tmdb', externalId: 42, title: 'The Matrix', year: 1999 },
            { source: 'tmdb', externalId: 43, title: 'Matrix Reloaded', year: 2003 },
          ],
        },
      }
    },
  }
  const discoverCardGrid = Vue.defineComponent({
    props: { items: { type: Array, required: true }, loading: { type: Boolean, default: false } },
    setup(props) {
      return () =>
        props.loading
          ? Vue.h('div', { loading: true })
          : Vue.h(
              'div',
              null,
              (props.items ?? []).map((item) => Vue.h('article', { mediaType: item.mediaType }, item.title)),
            )
    },
  })
  const modules = {
    vue: Vue,
    'vue-router': { useRoute: () => route, useRouter: () => ({ back() {} }) },
    'lucide-vue-next': { ArrowLeft: icon, SearchX: icon },
    '@/api/client': { default: api },
    '@/components/media/DiscoverCardGrid.vue': { default: discoverCardGrid },
    '@/components/media/DiscoverFilter.vue': { default: Vue.defineComponent({ setup: () => () => Vue.h('div') }) },
    '@/composables/useDiscoverFilter': {
      useDiscoverFilter: () => ({ hideInLibrary: Vue.ref(false), filterReady: Vue.ref(true), includeItem: () => true }),
    },
    '@/composables/useWatchedLibrary': {
      useWatchedLibrary: () => ({
        isWatched: () => false,
        isInLibrary: () => false,
        libraryMediaId: () => undefined,
        libraryReady: Vue.ref(true),
        libraryLoading: Vue.ref(false),
        libraryFailed: Vue.ref(false),
        fetchWatched() {},
        fetchLibraryItems() {},
        goToPreview() {},
      }),
    },
  }
  new Function('require', 'exports', outputText)((name) => {
    assert.ok(name in modules, `unexpected component import: ${name}`)
    return modules[name]
  }, exports)

  const root = node('root')
  const app = renderer.createApp(exports.default)
  app.mount(root)
  t.after(() => app.unmount())
  await setImmediate()
  await Vue.nextTick()
  await Vue.nextTick()
  return { root, requests, route }
}

test('search results fetch the query and render discover cards with the selected media type', async (t) => {
  const route = Vue.reactive({ name: 'search-results', query: { q: 'matrix', mediaType: 'movie' } })
  const view = await mountView(t, route)
  assert.equal(view.requests.length, 1)
  assert.deepEqual(view.requests[0].options.params.query, { query: 'matrix', mediaType: 'movie' })

  const cards = findAll(view.root, (entry) => entry.type === 'article')
  assert.equal(cards.length, 2)
  assert.ok(cards.every((entry) => entry.props.mediaType === 'movie'))
  assert.ok(textContent(view.root).includes('The Matrix'))
})

test('search results pass the series media type through to cards', async (t) => {
  const route = Vue.reactive({ name: 'search-results', query: { q: 'matrix', mediaType: 'series' } })
  const view = await mountView(t, route)
  assert.deepEqual(view.requests[0].options.params.query, { query: 'matrix', mediaType: 'series' })

  const cards = findAll(view.root, (entry) => entry.type === 'article')
  assert.equal(cards.length, 2)
  assert.ok(cards.every((entry) => entry.props.mediaType === 'series'))
})

test('an empty query does not call the search endpoint', async (t) => {
  const route = Vue.reactive({ name: 'search-results', query: {} })
  const view = await mountView(t, route)
  assert.equal(view.requests.length, 0)
  assert.equal(findAll(view.root, (entry) => entry.type === 'article').length, 0)
})

test('outgoing route changes do not refetch search results', async (t) => {
  const route = Vue.reactive({ name: 'search-results', query: { q: 'matrix', mediaType: 'movie' } })
  const view = await mountView(t, route)
  assert.equal(view.requests.length, 1)

  route.name = 'media-detail'
  route.query.q = 'outgoing route query'
  await Vue.nextTick()
  assert.equal(view.requests.length, 1)
})
