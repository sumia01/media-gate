import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { compileScript, parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import * as Vue from 'vue'

const { descriptor } = parse(readFileSync(new URL('../../components/media/DiscoverCard.vue', import.meta.url), 'utf8'))
const compiled = compileScript(descriptor, {
  id: 'discover-card-links-test',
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
  setText(child, text) {
    child.text = text
  },
  setElementText(child, text) {
    child.text = text
    child.children = []
  },
  patchProp(child, key, _previous, value) {
    child.props[key] = value
  },
  parentNode(child) {
    return child.parent
  },
  nextSibling(child) {
    return child.parent?.children[child.parent.children.indexOf(child) + 1] ?? null
  },
})

function findAll(root, predicate, found = []) {
  if (predicate(root)) found.push(root)
  for (const child of root.children) findAll(child, predicate, found)
  return found
}

function routeHref(to) {
  if (typeof to === 'string') return to
  if (to.name === 'media-detail') return `/media/${to.params.id}`
  return `/search/${to.params.source}/${to.params.externalId}?mediaType=${to.query.mediaType}`
}

const RouterLink = Vue.defineComponent({
  props: { to: { type: [Object, String], required: true }, custom: Boolean },
  setup(props, { slots }) {
    return () => {
      const href = routeHref(props.to)
      if (props.custom) return slots.default?.({ href, navigate() {} })
      return Vue.h('a', { href }, slots.default?.())
    }
  },
})

const icon = Vue.defineComponent({ setup: () => () => Vue.h('i') })

function mountCard(t, props = {}) {
  const exports = {}
  const modules = {
    vue: Vue,
    'lucide-vue-next': { Eye: icon, Home: icon },
  }
  new Function('require', 'exports', outputText)((name) => {
    assert.ok(name in modules, `unexpected component import: ${name}`)
    return modules[name]
  }, exports)
  const clicks = []
  const item = { source: 'tmdb', mediaType: 'movie', externalId: 42, title: 'Example', year: 2024 }
  const root = node('root')
  const app = renderer.createApp({
    setup: () => () =>
      Vue.h(exports.default, {
        ...props,
        item,
        onClick: (clicked) => clicks.push(clicked),
      }),
  })
  app.component('RouterLink', RouterLink)
  app.mount(root)
  t.after(() => app.unmount())
  const anchor = findAll(root, (entry) => entry.type === 'a')[0]
  assert.ok(anchor, 'media card renders as a real link')
  return { anchor, clicks, item }
}

function clickEvent(overrides = {}) {
  return {
    button: 0,
    defaultPrevented: false,
    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    altKey: false,
    preventDefault() {
      this.defaultPrevented = true
    },
    ...overrides,
  }
}

test('discover cards keep plain clicks in the SPA and expose a link for new-tab activation', (t) => {
  const { anchor, clicks, item } = mountCard(t)
  assert.equal(anchor.props.href, '/search/tmdb/42?mediaType=movie')

  const plain = clickEvent()
  anchor.props.onClick(plain)
  assert.equal(plain.defaultPrevented, true)
  assert.deepEqual(clicks, [item])

  for (const event of [
    clickEvent({ ctrlKey: true }),
    clickEvent({ metaKey: true }),
    clickEvent({ shiftKey: true }),
    clickEvent({ altKey: true }),
    clickEvent({ button: 1 }),
  ]) {
    anchor.props.onClick(event)
    assert.equal(event.defaultPrevented, false)
  }
  assert.deepEqual(clicks, [item], 'modified clicks fall through to the browser instead of router.push')
})

test('discover cards link known library items directly to media details', (t) => {
  const { anchor } = mountCard(t, { mediaId: 7 })
  assert.equal(anchor.props.href, '/media/7')
})
