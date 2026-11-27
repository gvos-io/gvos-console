/** Generic keyed-array diff for whole-set replace previews (gateways / rates / risk). */

export type ConfigDiffResult = {
  added: string[]
  removed: string[]
  changed: string[]
  kept: number
}

/** Stable identity for a row — prefer explicit key fields, else JSON fingerprint. */
export function rowKey(row: unknown, keyFields: string[]): string {
  if (row == null || typeof row !== 'object') {
    return JSON.stringify(row)
  }
  const o = row as Record<string, unknown>
  for (const f of keyFields) {
    if (o[f] != null && String(o[f]) !== '') {
      return String(o[f])
    }
  }
  return JSON.stringify(row)
}

function fingerprint(row: unknown): string {
  return JSON.stringify(row)
}

/**
 * Diff two object arrays by identity keys.
 * - added / removed: keys only present on one side
 * - changed: same key, different JSON body
 * - kept: same key and same body
 */
export function diffKeyedArrays(
  before: unknown[],
  after: unknown[],
  keyFields: string[],
): ConfigDiffResult {
  const oldMap = new Map<string, string>()
  for (const row of before) {
    oldMap.set(rowKey(row, keyFields), fingerprint(row))
  }
  const newMap = new Map<string, string>()
  for (const row of after) {
    newMap.set(rowKey(row, keyFields), fingerprint(row))
  }

  const added: string[] = []
  const removed: string[] = []
  const changed: string[] = []
  let kept = 0

  for (const [k, fp] of newMap) {
    if (!oldMap.has(k)) {
      added.push(k)
    } else if (oldMap.get(k) !== fp) {
      changed.push(k)
    } else {
      kept++
    }
  }
  for (const k of oldMap.keys()) {
    if (!newMap.has(k)) removed.push(k)
  }

  added.sort()
  removed.sort()
  changed.sort()
  return { added, removed, changed, kept }
}

export function diffSummary(d: ConfigDiffResult): string {
  return `新增 ${d.added.length} · 移除 ${d.removed.length} · 变更 ${d.changed.length} · 保留 ${d.kept}`
}
