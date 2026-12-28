const upstream = { owner: 'SagerNet', repo: 'sing-box' }
const version = /^v\d+\.\d+\.\d+(?:-[a-zA-Z0-9.-]+)?$/

function supported(tag) {
  const [major, minor] = tag.slice(1).split('.')
  return Number(major) > 1 || (Number(major) === 1 && Number(minor) >= 15)
}

function published(releases) {
  return releases.filter(r => !r.draft && r.published_at && version.test(r.tag_name))
    .sort((a, b) => b.published_at.localeCompare(a.published_at) || b.id - a.id)
}

exports.select = async ({ github, context }) => {
  const repos = github.rest.repos
  const manual = context.eventName === 'workflow_dispatch'
  const input = manual ? context.payload?.inputs?.version?.trim() : ''
  if (input) {
    const tag = input.startsWith('v') ? input : `v${input}`
    if (!version.test(tag)) throw new Error(`Invalid upstream version: ${input}`)
    if (!supported(tag)) {
      throw new Error('Upstream version must be 1.15 or newer')
    }
    const { data } = await repos.getReleaseByTag({ ...upstream, tag })
    if (data.tag_name !== tag || data.draft || !data.published_at) {
      throw new Error(`No published upstream release for ${tag}`)
    }
    return tag
  }
  // GitHub's latest endpoint excludes upstream prereleases.
  const { data } = await repos.listReleases({ ...upstream, per_page: 100 })
  const release = published(data).find(r => supported(r.tag_name))
  if (!release) throw new Error('No published upstream version')
  const tag = release.tag_name
  if (manual) return tag
  try {
    const { data: local } = await repos.getReleaseByTag({ ...context.repo, tag })
    if (!local.draft) return ''
  } catch (error) {
    if (error.status !== 404) throw error
  }
  return tag
}

exports.cleanup = async ({ github, context }) => {
  const { repos, git } = github.rest
  const all = await github.paginate(repos.listReleases, { ...context.repo, per_page: 100 })
  const managed = published(all).filter(r => r.body?.includes(
    `Upstream release https://github.com/SagerNet/sing-box/releases/tag/${r.tag_name}`))
  if (managed.length <= 10) return
  const { data: latest } = await repos.getLatestRelease(context.repo)
  const expired = managed.filter(r => r.id !== latest.id).reverse()
  for (const release of expired.slice(0, managed.length - 10)) {
    await repos.deleteRelease({ ...context.repo, release_id: release.id })
    await git.deleteRef({ ...context.repo, ref: `tags/${release.tag_name}` })
  }
}
