const { test } = require('node:test')
const assert = require('node:assert/strict')
const { select, cleanup } = require('./releases.cjs')

function release(id, tag = `v1.0.${id}`) {
  return {
    id, tag_name: tag, published_at: new Date(id * 1000).toISOString(),
    body: `Upstream release https://github.com/SagerNet/sing-box/releases/tag/${tag}`,
  }
}

test('schedule selects only the newest publication and manual runs rebuild it', async () => {
  const data = [release(1), { ...release(3), draft: true },
    { ...release(2, 'v1.1.0-beta.2'), prerelease: true }]
  const repos = {
    listReleases: async () => ({ data }),
    getReleaseByTag: async () => { throw Object.assign(new Error(), { status: 404 }) },
  }
  const args = { github: { rest: { repos } }, context: { eventName: 'schedule' } }
  assert.equal(await select(args), 'v1.1.0-beta.2')
  repos.getReleaseByTag = async () => ({ data: data[2] })
  assert.equal(await select(args), '')
  args.context.eventName = 'workflow_dispatch'
  assert.equal(await select(args), 'v1.1.0-beta.2')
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
