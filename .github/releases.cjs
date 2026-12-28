const upstream = { owner: 'SagerNet', repo: 'sing-box' }
const version = /^v\d+\.\d+\.\d+(?:-[a-zA-Z0-9.-]+)?$/

function published(releases) {
  return releases.filter(r => !r.draft && r.published_at && version.test(r.tag_name))
    .sort((a, b) => b.published_at.localeCompare(a.published_at) || b.id - a.id)
}

exports.select = async ({ github, context }) => {
  const repos = github.rest.repos
  // GitHub's latest endpoint excludes upstream prereleases.
  const { data } = await repos.listReleases({ ...upstream, per_page: 100 })
  const [release] = published(data)
  if (!release) throw new Error('No published upstream version')
  const tag = release.tag_name
  if (context.eventName === 'workflow_dispatch') return tag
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
