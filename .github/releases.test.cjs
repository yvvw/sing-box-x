const { test } = require('node:test')
const assert = require('node:assert/strict')
const { select, cleanup } = require('./releases.cjs')

function release(id, tag = `v1.0.${id}`) {
  return {
    id, tag_name: tag, published_at: new Date(id * 1000).toISOString(),
    body: `Upstream release https://github.com/SagerNet/sing-box/releases/tag/${tag}`,
  }
}

test('scheduled and blank manual runs skip an already published tag', async () => {
  const data = [release(4, 'v1.14.9'), { ...release(3, 'v1.16.0'), draft: true },
    { ...release(2, 'v1.15.0-beta.2'), prerelease: true }]
  const repos = {
    listReleases: async () => ({ data }),
    getReleaseByTag: async () => { throw Object.assign(new Error(), { status: 404 }) },
  }
  const args = { github: { rest: { repos } }, context: { eventName: 'schedule' } }
  assert.equal(await select(args), 'v1.15.0-beta.2')
  repos.getReleaseByTag = async () => ({ data: data[2] })
  assert.equal(await select(args), '')
  args.context.eventName = 'workflow_dispatch'
  for (const version of [undefined, '', '  ']) {
    args.context.payload = { inputs: { version } }
    assert.equal(await select(args), '')
  }
  repos.getReleaseByTag = async () => { throw Object.assign(new Error(), { status: 404 }) }
  assert.equal(await select(args), 'v1.15.0-beta.2')
})

test('manual builds resolve the requested published upstream tag directly', async () => {
  const tag = 'v1.15.0-beta.1'
  const data = { ...release(1, tag), prerelease: true }
  const repos = { getReleaseByTag: async query => {
    assert.deepEqual(query, { owner: 'SagerNet', repo: 'sing-box', tag })
    return { data }
  } }
  const run = version => select({ github: { rest: { repos } },
    context: { eventName: 'workflow_dispatch', payload: { inputs: { version } } } })
  assert.equal(await run(tag), tag)
  assert.equal(await run(' 1.15.0-beta.1 '), tag)
  await assert.rejects(run('main'), /Invalid upstream version/)
  await assert.rejects(run('v1.14.9'), /1.15 or newer/)
  data.draft = true
  await assert.rejects(run(tag), /No published/)
  data.draft = false
  data.published_at = null
  await assert.rejects(run(tag), /No published/)
})

test('schedule preserves a manually selected Latest until a new upstream release', async () => {
  const latest = release(1, 'v1.15.0-beta.1')
  const built = release(2, 'v1.15.0-beta.2')
  const data = [latest, built]
  const repos = {
    listReleases: async () => ({ data }),
    getLatestRelease: async () => ({ data: latest }),
    getReleaseByTag: async ({ tag }) => {
      if (tag === built.tag_name) return { data: built }
      throw Object.assign(new Error(), { status: 404 })
    },
  }
  const args = { github: { rest: { repos } }, context: { eventName: 'schedule' } }
  assert.equal(await select(args), '')
  data.push(release(3, 'v1.15.0-beta.3'))
  assert.equal(await select(args), 'v1.15.0-beta.3')
})

test('keep ten managed releases including Latest and leave unrelated tags alone', async () => {
  const data = Array.from({ length: 12 }, (_, i) => release(i + 1))
  data.push({ ...release(0), body: 'other' }, { ...release(13), draft: true })
  const removed = []
  const repos = {
    getLatestRelease: async () => ({ data: data[0] }),
    deleteRelease: async r => removed.push(r.release_id),
  }
  const git = { deleteRef: async r => removed.push(r.ref) }
  await cleanup({ github: { rest: { repos, git }, paginate: async () => data }, context: {} })
  assert.deepEqual(removed, [2, 'tags/v1.0.2', 3, 'tags/v1.0.3'])
})
